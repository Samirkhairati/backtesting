package models

import "time"

// CreateExperimentRequest represents the incoming JSON payload for an entire backtesting campaign
type CreateExperimentRequest struct {
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	Symbols     []string        `json:"symbols" binding:"required_without=Universe,omitempty,min=1"`
	// Universe selects a preset symbol list instead of Symbols. The API expands it into Symbols,
	// so it is never part of a stored config.
	Universe    string          `json:"universe,omitempty" binding:"omitempty,oneof=sp500 nasdaq100"`
	Strategies  []StrategySweep `json:"strategies" binding:"required,min=1"`
	Timeframes  []Timeframe     `json:"timeframes" binding:"required,min=1"`
}

type StrategySweep struct {
	Name       string                   `json:"name" binding:"required"`
	Parameters map[string][]interface{} `json:"parameters"`
}

type Timeframe struct {
	Start string `json:"start" binding:"required"`
	End   string `json:"end" binding:"required"`
}

// Experiment represents the parent experiment stored in the database
type Experiment struct {
	ID          string                  `json:"id"`
	UserID      string                  `json:"user_id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description"`
	Config      CreateExperimentRequest `json:"config"`
	Status        ExperimentStatus        `json:"status"`
	CreatedAt     time.Time               `json:"created_at"`
	StatusLogs    []ExperimentStatusLog   `json:"status_logs,omitempty"`
	// Progress is job counts read straight from the database, so clients can render
	// progress immediately without depending on live events (which have no replay).
	Progress *ExperimentProgress `json:"progress,omitempty"`
	// ServerTime lets clients correct for clock skew when showing live stage durations.
	ServerTime *time.Time `json:"server_time,omitempty"`
	ResultSummary map[string]interface{}  `json:"result_summary,omitempty"`
	EquityCurves  map[string]interface{}  `json:"equity_curves,omitempty"`
}

type JobProgress struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
}

type ExperimentProgress struct {
	Ingestion   JobProgress `json:"ingestion"`
	Backtesting JobProgress `json:"backtesting"`
}

type ExperimentStatusLog struct {
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
