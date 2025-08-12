package models

import (
	"time"
)

// SearchHistory represents a record in the searches table.
type SearchHistory struct {
	ID        int            `json:"id"`
	URL       string         `json:"url"`
	Result    AnalysisResult `json:"result"`
	CreatedAt time.Time      `json:"created_at"`
}

// AnalysisResult holds all the analysis data for a single URL.
type AnalysisResult struct {
	URL               string         `json:"url"`
	HTMLVersion       string         `json:"htmlVersion"`
	PageTitle         string         `json:"pageTitle"`
	Headings          map[string]int `json:"headings"`
	InternalLinks     int            `json:"internalLinks"`
	ExternalLinks     int            `json:"externalLinks"`
	AllLinks          []string       `json:"links"`
	InaccessibleLinks int            `json:"inaccessibleLinks"`
	HasLoginForm      bool           `json:"hasLoginForm"`
}
