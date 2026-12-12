package main

import (
	"encoding/json"
	"io"
	"time"
)

// Record is the per-URL entry written to the summary.
type Record struct {
	URL        string `json:"url"`
	Status     int    `json:"status"`
	Attempts   int    `json:"attempts"`
	DurationMS int64  `json:"duration_ms"`
	BodyBytes  int    `json:"body_bytes"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
}

// Summary is the document printed once every URL has been tried.
type Summary struct {
	Total       int      `json:"total"`
	Succeeded   int      `json:"succeeded"`
	Failed      int      `json:"failed"`
	GeneratedAt string   `json:"generated_at"`
	Records     []Record `json:"records"`
}

// NewSummary folds outcomes into a summary stamped with the given time.
func NewSummary(outcomes []Outcome, now time.Time) Summary {
	summary := Summary{
		Total:       len(outcomes),
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Records:     make([]Record, 0, len(outcomes)),
	}
	for _, outcome := range outcomes {
		if outcome.OK() {
			summary.Succeeded++
		} else {
			summary.Failed++
		}
		summary.Records = append(summary.Records, Record{
			URL:        outcome.URL,
			Status:     outcome.Status,
			Attempts:   outcome.Attempts,
			DurationMS: outcome.DurationMS,
			BodyBytes:  outcome.BodyBytes,
			OK:         outcome.OK(),
			Error:      outcome.Err,
		})
	}
	return summary
}

// WriteSummary encodes the summary as indented JSON followed by a newline.
func WriteSummary(w io.Writer, summary Summary) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(summary)
}
