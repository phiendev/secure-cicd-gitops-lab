package dto

import "time"

// CreateFindingInput is the input for the CreateFinding use case.
type CreateFindingInput struct {
	Title    string
	Package  string
	Severity string
}

// FindingOutput is the API-facing representation of a finding.
type FindingOutput struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Package   string    `json:"package"`
	Severity  string    `json:"severity"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
