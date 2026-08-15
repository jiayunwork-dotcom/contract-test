package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"contract-test/database"
	"contract-test/models"
)

var validHTTPMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true,
	"PATCH": true, "HEAD": true, "OPTIONS": true,
}

func ValidateContract(contract *models.Contract) error {
	if contract.ConsumerName == "" {
		return fmt.Errorf("consumer name is required")
	}
	if contract.ConsumerVersion == "" {
		return fmt.Errorf("consumer version is required")
	}
	if contract.ProviderName == "" {
		return fmt.Errorf("provider name is required")
	}

	for i, interaction := range contract.Content.Interactions {
		if !validHTTPMethods[strings.ToUpper(interaction.Request.Method)] {
			return fmt.Errorf("interaction %d: invalid HTTP method %s", i, interaction.Request.Method)
		}
		if !strings.HasPrefix(interaction.Request.Path, "/api") {
			return fmt.Errorf("interaction %d: path must start with /", i)
		}
	}

	return nil
}

func CreateContract(contract *models.Contract) error {
	if err := ValidateContract(contract); err != nil {
		return err
	}

	contentJSON, err := json.Marshal(contract.Content)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO contracts (id, consumer_name, consumer_version, provider_name, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (consumer_name, consumer_version, provider_name) DO UPDATE
		SET content = EXCLUDED.content, updated_at = CURRENT_TIMESTAMP
		RETURNING id, created_at, updated_at
	`

	contract.ID = uuid.New().String()
	contract.CreatedAt = time.Now()
	contract.UpdatedAt = time.Now()

	err = database.Pool.QueryRow(context.Background(), query,
		contract.ID, contract.ConsumerName, contract.ConsumerVersion,
		contract.ProviderName, contentJSON, contract.CreatedAt, contract.UpdatedAt).
		Scan(&contract.ID, &contract.CreatedAt, &contract.UpdatedAt)

	return err
}

func GetContract(id string) (*models.Contract, error) {
	var contract models.Contract
	var contentJSON []byte

	query := `
		SELECT id, consumer_name, consumer_version, provider_name, content, created_at, updated_at
		FROM contracts WHERE id = $1
	`

	err := database.Pool.QueryRow(context.Background(), query, id).Scan(
		&contract.ID, &contract.ConsumerName, &contract.ConsumerVersion,
		&contract.ProviderName, &contentJSON, &contract.CreatedAt, &contract.UpdatedAt)

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(contentJSON, &contract.Content)
	if err != nil {
		return nil, err
	}

	return &contract, nil
}

func ListContracts(consumerName, providerName string) ([]models.Contract, error) {
	var contracts []models.Contract

	query := `
		SELECT id, consumer_name, consumer_version, provider_name, content, created_at, updated_at
		FROM contracts WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if consumerName != "" {
		query += fmt.Sprintf(" AND consumer_name = $%d", argIdx)
		args = append(args, consumerName)
		argIdx++
	}

	if providerName != "" {
		query += fmt.Sprintf(" AND provider_name = $%d", argIdx)
		args = append(args, providerName)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var contract models.Contract
		var contentJSON []byte
		err := rows.Scan(&contract.ID, &contract.ConsumerName, &contract.ConsumerVersion,
			&contract.ProviderName, &contentJSON, &contract.CreatedAt, &contract.UpdatedAt)
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal(contentJSON, &contract.Content)
		if err != nil {
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func GetContractsByProvider(providerName string) ([]models.Contract, error) {
	return ListContracts("", providerName)
}

func DeleteContract(id string) error {
	query := `DELETE FROM contracts WHERE id = $1`
	_, err := database.Pool.Exec(context.Background(), query, id)
	return err
}
