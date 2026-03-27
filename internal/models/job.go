package models

import (
	"fmt"
	"strings"
	"time"
)

// Status represents the current state of a job application.
type Status string

const (
	StatusSaved     Status = "saved"
	StatusApplied   Status = "applied"
	StatusScreening Status = "screening"
	StatusInterview Status = "interview"
	StatusOffer     Status = "offer"
	StatusRejected  Status = "rejected"
	StatusWithdrawn Status = "withdrawn"
)

// AllStatuses returns every valid status in pipeline order.
func AllStatuses() []Status {
	return []Status{
		StatusSaved,
		StatusApplied,
		StatusScreening,
		StatusInterview,
		StatusOffer,
		StatusRejected,
		StatusWithdrawn,
	}
}

// ParseStatus converts a string to a Status, returning an error if invalid.
func ParseStatus(s string) (Status, error) {
	normalized := Status(strings.ToLower(strings.TrimSpace(s)))
	for _, valid := range AllStatuses() {
		if normalized == valid {
			return normalized, nil
		}
	}
	return "", fmt.Errorf("invalid status %q; valid statuses: %s", s, strings.Join(StatusStrings(), ", "))
}

// StatusStrings returns all valid status values as strings.
func StatusStrings() []string {
	statuses := AllStatuses()
	out := make([]string, len(statuses))
	for i, s := range statuses {
		out[i] = string(s)
	}
	return out
}

// JobApplication represents a single job application record.
type JobApplication struct {
	ID        int64
	Company   string
	Position  string
	URL       string
	Status    Status
	Salary    string
	Notes     string
	AppliedAt time.Time
	UpdatedAt time.Time
}

// StatusCounts holds aggregated counts per status.
type StatusCounts struct {
	Status Status
	Count  int
}

// Stats holds computed statistics about job applications.
type Stats struct {
	Total         int
	ByStatus      []StatusCounts
	ThisWeek      int
	ThisMonth     int
	ResponseRate  float64 // percentage of apps that moved past "applied"
	AvgResponseDays float64 // average days from applied to first status change
}
