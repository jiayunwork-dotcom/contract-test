package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"contract-test/database"
	"contract-test/models"
)

const (
	DefaultTimeoutMs   = 5000
	MaxConcurrentTasks = 3
)

type VerificationEngine struct {
	taskQueue    chan *models.VerificationTask
	runningTasks map[string]bool
	mu           sync.Mutex
	cancelMap    map[string]context.CancelFunc
}

var GlobalVerificationEngine = &VerificationEngine{
	taskQueue:    make(chan *models.VerificationTask, 100),
	runningTasks: make(map[string]bool),
	cancelMap:    make(map[string]context.CancelFunc),
}

func (ve *VerificationEngine) Start() {
	for i := 0; i < MaxConcurrentTasks; i++ {
		go ve.worker()
	}
}

func (ve *VerificationEngine) worker() {
	for task := range ve.taskQueue {
		ve.mu.Lock()
		if ve.runningTasks[task.ID] {
			ve.mu.Unlock()
			continue
		}
		ve.runningTasks[task.ID] = true
		ve.mu.Unlock()

		ctx, cancel := context.WithCancel(context.Background())
		ve.mu.Lock()
		ve.cancelMap[task.ID] = cancel
		ve.mu.Unlock()

		ve.processTask(ctx, task)

		ve.mu.Lock()
		delete(ve.runningTasks, task.ID)
		delete(ve.cancelMap, task.ID)
		ve.mu.Unlock()
	}
}

func (ve *VerificationEngine) processTask(ctx context.Context, task *models.VerificationTask) {
	startTime := time.Now()
	updateTaskStatus(task.ID, models.TaskStatusRunning, &startTime, nil)

	service, err := GetServiceByName(task.ProviderName)
	if err != nil {
		finishTask(task, fmt.Errorf("provider service not found: %w", err))
		return
	}

	contracts, err := GetContractsByProvider(task.ProviderName)
	if err != nil {
		finishTask(task, fmt.Errorf("failed to get contracts: %w", err))
		return
	}

	var wg sync.WaitGroup
	resultChan := make(chan *models.TaskResult, len(contracts)*10)

	for _, contract := range contracts {
		for _, interaction := range contract.Content.Interactions {
			wg.Add(1)
			go func(contract models.Contract, interaction models.Interaction) {
				defer wg.Done()

				select {
				case <-ctx.Done():
					resultChan <- &models.TaskResult{
						ID:                    uuid.New().String(),
						ContractID:            contract.ID,
						ConsumerName:          contract.ConsumerName,
						ConsumerVersion:       contract.ConsumerVersion,
						InteractionID:         interaction.ID,
						InteractionDescription: interaction.Description,
						Status:                models.ResultStatusCancelled,
					}
					return
				default:
				}

				result := verifyInteraction(service.VerificationURL, &interaction)
				result.ID = uuid.New().String()
				result.ContractID = contract.ID
				result.ConsumerName = contract.ConsumerName
				result.ConsumerVersion = contract.ConsumerVersion
				result.InteractionID = interaction.ID
				result.InteractionDescription = interaction.Description

				resultChan <- result
			}(contract, interaction)
		}
	}

	wg.Wait()
	close(resultChan)

	var results []models.TaskResult
	for result := range resultChan {
		results = append(results, *result)
		saveTaskResult(task.ID, result)
	}

	task.Results = results
	endTime := time.Now()
	updateTaskStatus(task.ID, models.TaskStatusCompleted, nil, &endTime)

	updateCompatibilityMatrix(task)

	checkForBreakingChanges(task)

	if task.CallbackURL != "" {
		sendCallback(task)
	}
}

func verifyInteraction(baseURL string, interaction *models.Interaction) *models.TaskResult {
	start := time.Now()
	result := &models.TaskResult{}

	timeout := time.Duration(DefaultTimeoutMs) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	url := baseURL + interaction.Request.Path

	var bodyReader io.Reader
	if interaction.Request.Body != nil {
		bodyJSON, _ := json.Marshal(interaction.Request.Body)
		bodyReader = bytes.NewReader(bodyJSON)
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(interaction.Request.Method), url, bodyReader)
	if err != nil {
		result.Status = models.ResultStatusFailed
		result.Error = fmt.Sprintf("Failed to create request: %v", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result
	}

	for key, value := range interaction.Request.Headers {
		req.Header.Set(key, value)
	}
	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result.Status = models.ResultStatusTimeout
			result.Error = "Request timeout"
		} else {
			result.Status = models.ResultStatusFailed
			result.Error = fmt.Sprintf("Request failed: %v", err)
		}
		result.DurationMs = time.Since(start).Milliseconds()
		return result
	}
	defer resp.Body.Close()

	result.DurationMs = time.Since(start).Milliseconds()

	actualBody, _ := io.ReadAll(resp.Body)
	var actualBodyJSON interface{}
	json.Unmarshal(actualBody, &actualBodyJSON)

	result.ActualResponse = &models.ActualResponse{
		Status:  resp.StatusCode,
		Headers: resp.Header,
		Body:    actualBodyJSON,
	}

	if resp.StatusCode != interaction.Response.Status {
		result.Status = models.ResultStatusFailed
		result.Error = fmt.Sprintf("Status code mismatch: expected %d, got %d", interaction.Response.Status, resp.StatusCode)
		return result
	}

	bodyMatch, matchErr := matchResponseBody(interaction.Response.Body, actualBodyJSON, interaction.Response.Matchers)
	if !bodyMatch {
		result.Status = models.ResultStatusFailed
		result.Error = fmt.Sprintf("Body mismatch: %v", matchErr)
		return result
	}

	result.Status = models.ResultStatusSuccess
	return result
}

func matchResponseBody(expected, actual interface{}, matchers *models.Matchers) (bool, error) {
	if expected == nil {
		return true, nil
	}

	expectedMap, ok := expected.(map[string]interface{})
	if !ok {
		return reflect.DeepEqual(expected, actual), nil
	}

	actualMap, ok := actual.(map[string]interface{})
	if !ok {
		return false, fmt.Errorf("actual response is not an object")
	}

	for key, expectedValue := range expectedMap {
		actualValue, exists := actualMap[key]
		if !exists {
			continue
		}

		if matchers.Body != nil {
			if pattern, ok := matchers.Body[key]; ok {
				actualStr := fmt.Sprintf("%v", actualValue)
				matched, err := regexp.MatchString(pattern, actualStr)
				if err == nil && !matched {
					return false, fmt.Errorf("regex mismatch for key %s: pattern %s, value %s", key, pattern, actualStr)
				}
				continue
			}
		}

		if !reflect.DeepEqual(expectedValue, actualValue) {
			return false, fmt.Errorf("value mismatch for key %s: expected %v, got %v", key, expectedValue, actualValue)
		}
	}

	return true, nil
}

func CreateVerificationTask(providerName, providerVersion, callbackURL string) (*models.VerificationTask, error) {
	task := &models.VerificationTask{
		ID:              uuid.New().String(),
		ProviderName:    providerName,
		ProviderVersion: providerVersion,
		Status:          models.TaskStatusPending,
		CallbackURL:     callbackURL,
		CreatedAt:       time.Now(),
	}

	query := `
		INSERT INTO verification_tasks (id, provider_name, provider_version, status, callback_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := database.Pool.Exec(context.Background(), query,
		task.ID, task.ProviderName, task.ProviderVersion, task.Status, task.CallbackURL, task.CreatedAt)

	if err != nil {
		return nil, err
	}

	GlobalVerificationEngine.taskQueue <- task

	return task, nil
}

func updateTaskStatus(taskID string, status models.TaskStatus, startTime, endTime *time.Time) error {
	query := `UPDATE verification_tasks SET status = $1`
	args := []interface{}{status}
	argIdx := 2

	if startTime != nil {
		query += fmt.Sprintf(", start_time = $%d", argIdx)
		args = append(args, *startTime)
		argIdx++
	}
	if endTime != nil {
		query += fmt.Sprintf(", end_time = $%d", argIdx)
		args = append(args, *endTime)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIdx)
	args = append(args, taskID)

	_, err := database.Pool.Exec(context.Background(), query, args...)
	return err
}

func saveTaskResult(taskID string, result *models.TaskResult) error {
	actualResponseJSON, _ := json.Marshal(result.ActualResponse)

	// First try with interaction_description column
	query := `
		INSERT INTO task_results (id, task_id, contract_id, consumer_name, consumer_version, interaction_id, interaction_description, status, error, actual_response, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := database.Pool.Exec(context.Background(), query,
		result.ID, taskID, result.ContractID, result.ConsumerName, result.ConsumerVersion,
		result.InteractionID, result.InteractionDescription, result.Status, result.Error,
		actualResponseJSON, result.DurationMs)

	if err != nil {
		// Fallback: try without interaction_description column
		queryFallback := `
			INSERT INTO task_results (id, task_id, contract_id, consumer_name, consumer_version, interaction_id, status, error, actual_response, duration_ms)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`
		_, err = database.Pool.Exec(context.Background(), queryFallback,
			result.ID, taskID, result.ContractID, result.ConsumerName, result.ConsumerVersion,
			result.InteractionID, result.Status, result.Error, actualResponseJSON, result.DurationMs)
	}

	return err
}

func finishTask(task *models.VerificationTask, err error) {
	endTime := time.Now()
	if err != nil {
		updateTaskStatus(task.ID, models.TaskStatusCompleted, nil, &endTime)
	}
}

func GetVerificationTask(id string) (*models.VerificationTask, error) {
	var task models.VerificationTask

	query := `
		SELECT id, provider_name, provider_version, status, callback_url, start_time, end_time, created_at
		FROM verification_tasks WHERE id = $1
	`

	err := database.Pool.QueryRow(context.Background(), query, id).Scan(
		&task.ID, &task.ProviderName, &task.ProviderVersion, &task.Status,
		&task.CallbackURL, &task.StartTime, &task.EndTime, &task.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func ListVerificationTasks(providerName string, status models.TaskStatus, limit int) ([]models.VerificationTask, error) {
	var tasks []models.VerificationTask

	query := `
		SELECT id, provider_name, provider_version, status, callback_url, start_time, end_time, created_at
		FROM verification_tasks WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if providerName != "" {
		query += fmt.Sprintf(" AND provider_name = $%d", argIdx)
		args = append(args, providerName)
		argIdx++
	}

	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task models.VerificationTask
		err := rows.Scan(&task.ID, &task.ProviderName, &task.ProviderVersion, &task.Status,
			&task.CallbackURL, &task.StartTime, &task.EndTime, &task.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func CancelVerificationTask(taskID string) error {
	GlobalVerificationEngine.mu.Lock()
	defer GlobalVerificationEngine.mu.Unlock()

	if cancel, ok := GlobalVerificationEngine.cancelMap[taskID]; ok {
		cancel()
	}

	query := `UPDATE verification_tasks SET status = $1, end_time = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := database.Pool.Exec(context.Background(), query, models.TaskStatusCancelled, taskID)
	return err
}

func GetTaskResults(taskID string) ([]models.TaskResult, error) {
	var results []models.TaskResult

	query := `
		SELECT id, contract_id, consumer_name, consumer_version, interaction_id, status, error, actual_response, duration_ms
		FROM task_results WHERE task_id = $1
	`

	rows, err := database.Pool.Query(context.Background(), query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var result models.TaskResult
		var actualResponseJSON []byte
		err := rows.Scan(&result.ID, &result.ContractID, &result.ConsumerName, &result.ConsumerVersion,
			&result.InteractionID, &result.Status, &result.Error, &actualResponseJSON, &result.DurationMs)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(actualResponseJSON, &result.ActualResponse)
		results = append(results, result)
	}

	return results, nil
}

func VerifyWebhookSignature(secret string, payload []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := "sha256:" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func sendCallback(task *models.VerificationTask) {
	payload := map[string]interface{}{
		"task_id":           task.ID,
		"provider_name":     task.ProviderName,
		"provider_version":  task.ProviderVersion,
		"status":            task.Status,
		"total_tests":       len(task.Results),
		"success_count":     countResultsByStatus(task.Results, models.ResultStatusSuccess),
		"failed_count":      countResultsByStatus(task.Results, models.ResultStatusFailed),
		"timeout_count":     countResultsByStatus(task.Results, models.ResultStatusTimeout),
		"cancelled_count":   countResultsByStatus(task.Results, models.ResultStatusCancelled),
	}

	payloadJSON, _ := json.Marshal(payload)
	http.Post(task.CallbackURL, "application/json", bytes.NewReader(payloadJSON))
}

func countResultsByStatus(results []models.TaskResult, status models.ResultStatus) int {
	count := 0
	for _, r := range results {
		if r.Status == status {
			count++
		}
	}
	return count
}
