package database

import (
	"context"
)

func Migrate() error {
	schema := `
		CREATE TABLE IF NOT EXISTS teams (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE,
			description TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS services (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE,
			team_id VARCHAR(36) NOT NULL REFERENCES teams(id),
			verification_url VARCHAR(1024),
			webhook_secret VARCHAR(255),
			latest_version VARCHAR(128),
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS contracts (
			id VARCHAR(36) PRIMARY KEY,
			consumer_name VARCHAR(255) NOT NULL,
			consumer_version VARCHAR(128) NOT NULL,
			provider_name VARCHAR(255) NOT NULL,
			content JSONB NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(consumer_name, consumer_version, provider_name)
		);

		CREATE INDEX IF NOT EXISTS idx_contracts_consumer ON contracts(consumer_name);
		CREATE INDEX IF NOT EXISTS idx_contracts_provider ON contracts(provider_name);

		CREATE TABLE IF NOT EXISTS verification_tasks (
			id VARCHAR(36) PRIMARY KEY,
			provider_name VARCHAR(255) NOT NULL,
			provider_version VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'pending',
			callback_url VARCHAR(1024),
			start_time TIMESTAMP,
			end_time TIMESTAMP,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_verification_tasks_provider ON verification_tasks(provider_name);
		CREATE INDEX IF NOT EXISTS idx_verification_tasks_status ON verification_tasks(status);

		CREATE TABLE IF NOT EXISTS task_results (
			id VARCHAR(36) PRIMARY KEY,
			task_id VARCHAR(36) NOT NULL REFERENCES verification_tasks(id) ON DELETE CASCADE,
			contract_id VARCHAR(36) NOT NULL REFERENCES contracts(id),
			consumer_name VARCHAR(255) NOT NULL,
			consumer_version VARCHAR(128) NOT NULL,
			interaction_id VARCHAR(36) NOT NULL,
			interaction_description TEXT,
			status VARCHAR(32) NOT NULL,
			error TEXT,
			actual_response JSONB,
			duration_ms BIGINT NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_task_results_task ON task_results(task_id);

		CREATE TABLE IF NOT EXISTS compatibility_matrix (
			id VARCHAR(36) PRIMARY KEY,
			provider_name VARCHAR(255) NOT NULL,
			provider_version VARCHAR(128) NOT NULL,
			consumer_name VARCHAR(255) NOT NULL,
			consumer_version VARCHAR(128) NOT NULL,
			status VARCHAR(32) NOT NULL DEFAULT 'unverified',
			verification_task_id VARCHAR(36) REFERENCES verification_tasks(id),
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(provider_name, provider_version, consumer_name, consumer_version)
		);

		CREATE INDEX IF NOT EXISTS idx_compatibility_matrix_provider ON compatibility_matrix(provider_name);
		CREATE INDEX IF NOT EXISTS idx_compatibility_matrix_consumer ON compatibility_matrix(consumer_name);

		CREATE TABLE IF NOT EXISTS alerts (
			id VARCHAR(36) PRIMARY KEY,
			type VARCHAR(64) NOT NULL,
			team_id VARCHAR(36) NOT NULL REFERENCES teams(id),
			provider_name VARCHAR(255) NOT NULL,
			provider_version VARCHAR(128) NOT NULL,
			consumer_name VARCHAR(255) NOT NULL,
			consumer_version VARCHAR(128) NOT NULL,
			message TEXT NOT NULL,
			is_read BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_alerts_team ON alerts(team_id);
		CREATE INDEX IF NOT EXISTS idx_alerts_is_read ON alerts(is_read);
	`

	_, err := Pool.Exec(context.Background(), schema)
	if err != nil {
		return err
	}

	// Add interaction_description column if it doesn't exist
	_, err = Pool.Exec(context.Background(), `
		ALTER TABLE task_results ADD COLUMN IF NOT EXISTS interaction_description TEXT;
	`)
	return err
}
