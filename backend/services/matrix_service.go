package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"contract-test/database"
	"contract-test/models"
)

func updateCompatibilityMatrix(task *models.VerificationTask) error {
	resultsByConsumer := make(map[string]map[string][]models.TaskResult)
	for _, result := range task.Results {
		key := fmt.Sprintf("%s|%s", result.ConsumerName, result.ConsumerVersion)
		if _, ok := resultsByConsumer[key]; !ok {
			resultsByConsumer[key] = make(map[string][]models.TaskResult)
		}
		resultsByConsumer[key][result.ContractID] = append(resultsByConsumer[key][result.ContractID], result)
	}

	for key, contractResults := range resultsByConsumer {
		parts := splitKey(key)
		if len(parts) != 2 {
			continue
		}
		consumerName, consumerVersion := parts[0], parts[1]

		allSuccess := true
		for _, results := range contractResults {
			for _, r := range results {
				if r.Status != models.ResultStatusSuccess {
					allSuccess = false
					break
				}
			}
			if !allSuccess {
				break
			}
		}

		status := models.CompatibilityStatusCompatible
		if !allSuccess {
			status = models.CompatibilityStatusIncompatible
		}

		err := upsertCompatibilityMatrix(task.ProviderName, task.ProviderVersion,
			consumerName, consumerVersion, status, task.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func splitKey(key string) []string {
	parts := make([]string, 0, 2)
	lastIdx := 0
	for i, c := range key {
		if c == '|' {
			parts = append(parts, key[lastIdx:i])
			lastIdx = i + 1
		}
	}
	if lastIdx < len(key) {
		parts = append(parts, key[lastIdx:])
	}
	return parts
}

func upsertCompatibilityMatrix(providerName, providerVersion, consumerName, consumerVersion string, status models.CompatibilityStatus, taskID string) error {
	query := `
		INSERT INTO compatibility_matrix (id, provider_name, provider_version, consumer_name, consumer_version, status, verification_task_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (provider_name, provider_version, consumer_name, consumer_version) DO UPDATE
		SET status = EXCLUDED.status, verification_task_id = EXCLUDED.verification_task_id, updated_at = CURRENT_TIMESTAMP
	`

	id := uuid.New().String()
	now := time.Now()

	_, err := database.Pool.Exec(context.Background(), query,
		id, providerName, providerVersion, consumerName, consumerVersion, status, taskID, now, now)

	return err
}

func GetCompatibilityMatrix(providerName, consumerName string, startDate, endDate time.Time) ([]models.CompatibilityMatrix, error) {
	var matrix []models.CompatibilityMatrix

	query := `
		SELECT id, provider_name, provider_version, consumer_name, consumer_version, status, verification_task_id, created_at, updated_at
		FROM compatibility_matrix WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if providerName != "" {
		query += fmt.Sprintf(" AND provider_name = $%d", argIdx)
		args = append(args, providerName)
		argIdx++
	}

	if consumerName != "" {
		query += fmt.Sprintf(" AND consumer_name = $%d", argIdx)
		args = append(args, consumerName)
		argIdx++
	}

	if !startDate.IsZero() {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, startDate)
		argIdx++
	}

	if !endDate.IsZero() {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, endDate)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.CompatibilityMatrix
		err := rows.Scan(&item.ID, &item.ProviderName, &item.ProviderVersion,
			&item.ConsumerName, &item.ConsumerVersion, &item.Status,
			&item.VerificationTaskID, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		matrix = append(matrix, item)
	}

	return matrix, nil
}

func checkForBreakingChanges(task *models.VerificationTask) error {
	for _, result := range task.Results {
		if result.Status != models.ResultStatusSuccess {
			query := `
				SELECT status FROM compatibility_matrix
				WHERE provider_name = $1 AND provider_version != $2
				AND consumer_name = $3 AND consumer_version = $4
				ORDER BY created_at DESC LIMIT 1
			`

			var prevStatus models.CompatibilityStatus
			err := database.Pool.QueryRow(context.Background(), query,
				task.ProviderName, task.ProviderVersion,
				result.ConsumerName, result.ConsumerVersion).Scan(&prevStatus)

			if err == nil && prevStatus == models.CompatibilityStatusCompatible {
				service, _ := GetServiceByName(task.ProviderName)
				if service != nil {
					CreateAlert(service.TeamID, task.ProviderName, task.ProviderVersion,
						result.ConsumerName, result.ConsumerVersion,
						fmt.Sprintf("Breaking change detected: Provider %s version %s broke compatibility with Consumer %s version %s",
							task.ProviderName, task.ProviderVersion, result.ConsumerName, result.ConsumerVersion))
				}
			}
		}
	}
	return nil
}

func CreateAlert(teamID, providerName, providerVersion, consumerName, consumerVersion, message string) error {
	alert := &models.Alert{
		ID:              uuid.New().String(),
		Type:            models.AlertTypeBreakingChange,
		TeamID:          teamID,
		ProviderName:    providerName,
		ProviderVersion: providerVersion,
		ConsumerName:    consumerName,
		ConsumerVersion: consumerVersion,
		Message:         message,
		IsRead:          false,
		CreatedAt:       time.Now(),
	}

	query := `
		INSERT INTO alerts (id, type, team_id, provider_name, provider_version, consumer_name, consumer_version, message, is_read, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := database.Pool.Exec(context.Background(), query,
		alert.ID, alert.Type, alert.TeamID, alert.ProviderName, alert.ProviderVersion,
		alert.ConsumerName, alert.ConsumerVersion, alert.Message, alert.IsRead, alert.CreatedAt)

	return err
}

func ListAlerts(teamID string, isRead *bool) ([]models.Alert, error) {
	var alerts []models.Alert

	query := `
		SELECT id, type, team_id, provider_name, provider_version, consumer_name, consumer_version, message, is_read, created_at
		FROM alerts WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if teamID != "" {
		query += fmt.Sprintf(" AND team_id = $%d", argIdx)
		args = append(args, teamID)
		argIdx++
	}

	if isRead != nil {
		query += fmt.Sprintf(" AND is_read = $%d", argIdx)
		args = append(args, *isRead)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var alert models.Alert
		err := rows.Scan(&alert.ID, &alert.Type, &alert.TeamID, &alert.ProviderName, &alert.ProviderVersion,
			&alert.ConsumerName, &alert.ConsumerVersion, &alert.Message, &alert.IsRead, &alert.CreatedAt)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

func MarkAlertAsRead(alertID string) error {
	query := `UPDATE alerts SET is_read = true WHERE id = $1`
	_, err := database.Pool.Exec(context.Background(), query, alertID)
	return err
}

func GetTopology() (*models.Topology, error) {
	topology := &models.Topology{
		Nodes: []models.TopologyNode{},
		Edges: []models.TopologyEdge{},
	}

	nodeMap := make(map[string]models.TopologyNode)

	query := `
		SELECT DISTINCT consumer_name FROM contracts
		UNION
		SELECT DISTINCT provider_name FROM contracts
	`
	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var serviceName string
		rows.Scan(&serviceName)
		node := models.TopologyNode{
			ServiceName:  serviceName,
			HealthStatus: models.HealthStatusUnknown,
		}
		nodeMap[serviceName] = node
	}

	edgeQuery := `
		SELECT DISTINCT consumer_name, provider_name FROM contracts
	`
	edgeRows, err := database.Pool.Query(context.Background(), edgeQuery)
	if err != nil {
		return nil, err
	}
	defer edgeRows.Close()

	for edgeRows.Next() {
		var consumerName, providerName string
		edgeRows.Scan(&consumerName, &providerName)

		if node, ok := nodeMap[consumerName]; ok {
			node.IsConsumer = true
			nodeMap[consumerName] = node
		}
		if node, ok := nodeMap[providerName]; ok {
			node.IsProvider = true
			nodeMap[providerName] = node
		}

		edge := models.TopologyEdge{
			ConsumerName: consumerName,
			ProviderName: providerName,
		}

		statusQuery := `
			SELECT status FROM compatibility_matrix
			WHERE consumer_name = $1 AND provider_name = $2
			ORDER BY created_at DESC LIMIT 1
		`
		var status models.CompatibilityStatus
		err := database.Pool.QueryRow(context.Background(), statusQuery, consumerName, providerName).Scan(&status)
		if err == nil {
			edge.CompatibilityStatus = status
		} else {
			edge.CompatibilityStatus = models.CompatibilityStatusUnverified
		}

		topology.Edges = append(topology.Edges, edge)
	}

	for _, node := range nodeMap {
		topology.Nodes = append(topology.Nodes, node)
	}

	return topology, nil
}
