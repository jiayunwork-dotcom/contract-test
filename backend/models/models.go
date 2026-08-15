package models

import (
	"time"
)

type Team struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Service struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	TeamID           string    `json:"team_id"`
	VerificationURL  string    `json:"verification_url"`
	WebhookSecret    string    `json:"webhook_secret"`
	LatestVersion    string    `json:"latest_version"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Contract struct {
	ID               string          `json:"id"`
	ConsumerName     string          `json:"consumer_name"`
	ConsumerVersion  string          `json:"consumer_version"`
	ProviderName     string          `json:"provider_name"`
	Content          ContractContent `json:"content"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type ContractContent struct {
	Interactions []Interaction `json:"interactions"`
}

type Interaction struct {
	ID             string              `json:"id"`
	Description    string              `json:"description"`
	Request        InteractionRequest  `json:"request"`
	Response       InteractionResponse `json:"response"`
}

type InteractionRequest struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers"`
	Body    interface{}       `json:"body"`
}

type InteractionResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    interface{}       `json:"body"`
	Matchers *Matchers        `json:"matchers,omitempty"`
}

type Matchers struct {
	Body map[string]string `json:"body"`
}

type VerificationTask struct {
	ID             string          `json:"id"`
	ProviderName   string          `json:"provider_name"`
	ProviderVersion string         `json:"provider_version"`
	Status         TaskStatus      `json:"status"`
	Results        []TaskResult    `json:"results"`
	StartTime      *time.Time      `json:"start_time"`
	EndTime        *time.Time      `json:"end_time"`
	CreatedAt      time.Time       `json:"created_at"`
	CallbackURL    string          `json:"callback_url,omitempty"`
}

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

type TaskResult struct {
	ID                    string        `json:"id"`
	ContractID            string        `json:"contract_id"`
	ConsumerName          string        `json:"consumer_name"`
	ConsumerVersion       string        `json:"consumer_version"`
	InteractionID         string        `json:"interaction_id"`
	InteractionDescription string       `json:"interaction_description,omitempty"`
	Status                ResultStatus  `json:"status"`
	Error                 string        `json:"error,omitempty"`
	ActualResponse        *ActualResponse `json:"actual_response,omitempty"`
	DurationMs            int64         `json:"duration_ms"`
}

type ResultStatus string

const (
	ResultStatusSuccess   ResultStatus = "success"
	ResultStatusFailed    ResultStatus = "failed"
	ResultStatusCancelled ResultStatus = "cancelled"
	ResultStatusTimeout   ResultStatus = "timeout"
)

type ActualResponse struct {
	Status  int         `json:"status"`
	Headers interface{} `json:"headers"`
	Body    interface{} `json:"body"`
}

type CompatibilityMatrix struct {
	ID              string          `json:"id"`
	ProviderName    string          `json:"provider_name"`
	ProviderVersion string          `json:"provider_version"`
	ConsumerName    string          `json:"consumer_name"`
	ConsumerVersion string          `json:"consumer_version"`
	Status          CompatibilityStatus `json:"status"`
	VerificationTaskID string       `json:"verification_task_id,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type CompatibilityStatus string

const (
	CompatibilityStatusCompatible    CompatibilityStatus = "compatible"
	CompatibilityStatusIncompatible  CompatibilityStatus = "incompatible"
	CompatibilityStatusUnverified    CompatibilityStatus = "unverified"
)

type Alert struct {
	ID              string          `json:"id"`
	Type            AlertType       `json:"type"`
	TeamID          string          `json:"team_id"`
	ProviderName    string          `json:"provider_name"`
	ProviderVersion string          `json:"provider_version"`
	ConsumerName    string          `json:"consumer_name"`
	ConsumerVersion string          `json:"consumer_version"`
	Message         string          `json:"message"`
	IsRead          bool            `json:"is_read"`
	CreatedAt       time.Time       `json:"created_at"`
}

type AlertType string

const (
	AlertTypeBreakingChange AlertType = "breaking_change"
)

type TopologyNode struct {
	ServiceName    string             `json:"service_name"`
	LatestVersion  string             `json:"latest_version"`
	HealthStatus   HealthStatus       `json:"health_status"`
	IsConsumer     bool               `json:"is_consumer"`
	IsProvider     bool               `json:"is_provider"`
}

type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusUnknown   HealthStatus = "unknown"
)

type TopologyEdge struct {
	ConsumerName    string             `json:"consumer_name"`
	ProviderName    string             `json:"provider_name"`
	CompatibilityStatus CompatibilityStatus `json:"compatibility_status"`
}

type Topology struct {
	Nodes []TopologyNode `json:"nodes"`
	Edges []TopologyEdge `json:"edges"`
}
