package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"contract-test/database"
	"contract-test/models"
)

func CreateService(service *models.Service) error {
	service.ID = uuid.New().String()
	service.CreatedAt = time.Now()
	service.UpdatedAt = time.Now()

	query := `
		INSERT INTO services (id, name, team_id, verification_url, webhook_secret, latest_version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := database.Pool.Exec(context.Background(), query,
		service.ID, service.Name, service.TeamID, service.VerificationURL,
		service.WebhookSecret, service.LatestVersion, service.CreatedAt, service.UpdatedAt)

	return err
}

func GetService(id string) (*models.Service, error) {
	var service models.Service

	query := `
		SELECT id, name, team_id, verification_url, webhook_secret, latest_version, created_at, updated_at
		FROM services WHERE id = $1
	`

	err := database.Pool.QueryRow(context.Background(), query, id).Scan(
		&service.ID, &service.Name, &service.TeamID, &service.VerificationURL,
		&service.WebhookSecret, &service.LatestVersion, &service.CreatedAt, &service.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &service, nil
}

func GetServiceByName(name string) (*models.Service, error) {
	var service models.Service

	query := `
		SELECT id, name, team_id, verification_url, webhook_secret, latest_version, created_at, updated_at
		FROM services WHERE name = $1
	`

	err := database.Pool.QueryRow(context.Background(), query, name).Scan(
		&service.ID, &service.Name, &service.TeamID, &service.VerificationURL,
		&service.WebhookSecret, &service.LatestVersion, &service.CreatedAt, &service.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &service, nil
}

func ListServices(teamID string) ([]models.Service, error) {
	var services []models.Service

	query := `
		SELECT id, name, team_id, verification_url, webhook_secret, latest_version, created_at, updated_at
		FROM services
	`
	var args []interface{}
	if teamID != "" {
		query += " WHERE team_id = $1"
		args = append(args, teamID)
	}
	query += " ORDER BY name ASC"

	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var service models.Service
		err := rows.Scan(&service.ID, &service.Name, &service.TeamID, &service.VerificationURL,
			&service.WebhookSecret, &service.LatestVersion, &service.CreatedAt, &service.UpdatedAt)
		if err != nil {
			return nil, err
		}
		services = append(services, service)
	}

	return services, nil
}

func UpdateService(id string, service *models.Service) error {
	service.UpdatedAt = time.Now()

	query := `
		UPDATE services SET name = $1, team_id = $2, verification_url = $3, webhook_secret = $4, latest_version = $5, updated_at = $6
		WHERE id = $7
	`

	_, err := database.Pool.Exec(context.Background(), query,
		service.Name, service.TeamID, service.VerificationURL, service.WebhookSecret,
		service.LatestVersion, service.UpdatedAt, id)

	return err
}

func DeleteService(id string) error {
	query := `DELETE FROM services WHERE id = $1`
	_, err := database.Pool.Exec(context.Background(), query, id)
	return err
}

func CreateTeam(team *models.Team) error {
	team.ID = uuid.New().String()
	team.CreatedAt = time.Now()
	team.UpdatedAt = time.Now()

	query := `
		INSERT INTO teams (id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := database.Pool.Exec(context.Background(), query,
		team.ID, team.Name, team.Description, team.CreatedAt, team.UpdatedAt)

	return err
}

func ListTeams() ([]models.Team, error) {
	var teams []models.Team

	query := `
		SELECT id, name, description, created_at, updated_at
		FROM teams ORDER BY name ASC
	`

	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var team models.Team
		err := rows.Scan(&team.ID, &team.Name, &team.Description, &team.CreatedAt, &team.UpdatedAt)
		if err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func GetTeam(id string) (*models.Team, error) {
	var team models.Team

	query := `
		SELECT id, name, description, created_at, updated_at
		FROM teams WHERE id = $1
	`

	err := database.Pool.QueryRow(context.Background(), query, id).Scan(
		&team.ID, &team.Name, &team.Description, &team.CreatedAt, &team.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &team, nil
}
