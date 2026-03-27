package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Jesseman-418/jobhunt/internal/models"
)

// Store wraps a database connection and provides query methods.
type Store struct {
	db *sql.DB
}

// NewStore creates a new Store from an open database connection.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// InsertJob adds a new job application and returns the created record.
func (s *Store) InsertJob(j *models.JobApplication) (*models.JobApplication, error) {
	now := time.Now().UTC()
	result, err := s.db.Exec(`
		INSERT INTO jobs (company, position, url, status, salary, notes, applied_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, j.Company, j.Position, j.URL, string(j.Status), j.Salary, j.Notes, now, now)
	if err != nil {
		return nil, fmt.Errorf("inserting job: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("getting last insert id: %w", err)
	}

	j.ID = id
	j.AppliedAt = now
	j.UpdatedAt = now
	return j, nil
}

// ListFilter specifies optional filters for listing jobs.
type ListFilter struct {
	Status  string
	Company string
}

// ListJobs returns job applications matching the given filters.
func (s *Store) ListJobs(filter ListFilter) ([]models.JobApplication, error) {
	query := "SELECT id, company, position, url, status, salary, notes, applied_at, updated_at FROM jobs"
	var conditions []string
	var args []interface{}

	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, strings.ToLower(filter.Status))
	}
	if filter.Company != "" {
		conditions = append(conditions, "LOWER(company) LIKE ?")
		args = append(args, "%"+strings.ToLower(filter.Company)+"%")
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY updated_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing jobs: %w", err)
	}
	defer rows.Close()

	return scanJobs(rows)
}

// GetJob returns a single job application by ID.
func (s *Store) GetJob(id int64) (*models.JobApplication, error) {
	row := s.db.QueryRow(`
		SELECT id, company, position, url, status, salary, notes, applied_at, updated_at
		FROM jobs WHERE id = ?
	`, id)

	j, err := scanJob(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job with ID %d not found", id)
		}
		return nil, fmt.Errorf("getting job %d: %w", id, err)
	}
	return j, nil
}

// UpdateStatus changes the status of a job application.
func (s *Store) UpdateStatus(id int64, status models.Status) error {
	now := time.Now().UTC()
	result, err := s.db.Exec(`
		UPDATE jobs SET status = ?, updated_at = ? WHERE id = ?
	`, string(status), now, id)
	if err != nil {
		return fmt.Errorf("updating job %d: %w", id, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("job with ID %d not found", id)
	}
	return nil
}

// UpdateFields updates specified fields on a job application.
func (s *Store) UpdateFields(id int64, fields map[string]string) error {
	if len(fields) == 0 {
		return nil
	}

	setClauses := []string{"updated_at = ?"}
	args := []interface{}{time.Now().UTC()}

	allowed := map[string]bool{
		"company":  true,
		"position": true,
		"url":      true,
		"status":   true,
		"salary":   true,
		"notes":    true,
	}

	for k, v := range fields {
		if !allowed[k] {
			return fmt.Errorf("unknown field: %s", k)
		}
		setClauses = append(setClauses, k+" = ?")
		args = append(args, v)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE jobs SET %s WHERE id = ?", strings.Join(setClauses, ", "))

	result, err := s.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("updating job %d: %w", id, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("job with ID %d not found", id)
	}
	return nil
}

// DeleteJob removes a job application by ID.
func (s *Store) DeleteJob(id int64) error {
	result, err := s.db.Exec("DELETE FROM jobs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deleting job %d: %w", id, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("job with ID %d not found", id)
	}
	return nil
}

// GetStats computes aggregate statistics about all job applications.
func (s *Store) GetStats() (*models.Stats, error) {
	stats := &models.Stats{}

	// Total count
	if err := s.db.QueryRow("SELECT COUNT(*) FROM jobs").Scan(&stats.Total); err != nil {
		return nil, fmt.Errorf("counting jobs: %w", err)
	}

	// Count by status
	rows, err := s.db.Query("SELECT status, COUNT(*) FROM jobs GROUP BY status ORDER BY COUNT(*) DESC")
	if err != nil {
		return nil, fmt.Errorf("counting by status: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sc models.StatusCounts
		var status string
		if err := rows.Scan(&status, &sc.Count); err != nil {
			return nil, fmt.Errorf("scanning status count: %w", err)
		}
		sc.Status = models.Status(status)
		stats.ByStatus = append(stats.ByStatus, sc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating status counts: %w", err)
	}

	// This week
	weekAgo := time.Now().UTC().AddDate(0, 0, -7)
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM jobs WHERE applied_at >= ?", weekAgo,
	).Scan(&stats.ThisWeek); err != nil {
		return nil, fmt.Errorf("counting this week: %w", err)
	}

	// This month
	monthAgo := time.Now().UTC().AddDate(0, -1, 0)
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM jobs WHERE applied_at >= ?", monthAgo,
	).Scan(&stats.ThisMonth); err != nil {
		return nil, fmt.Errorf("counting this month: %w", err)
	}

	// Response rate: apps that moved past "applied" or "saved"
	if stats.Total > 0 {
		var responded int
		if err := s.db.QueryRow(`
			SELECT COUNT(*) FROM jobs
			WHERE status NOT IN ('saved', 'applied')
		`).Scan(&responded); err != nil {
			return nil, fmt.Errorf("computing response rate: %w", err)
		}
		stats.ResponseRate = float64(responded) / float64(stats.Total) * 100
	}

	// Average days from creation to last update (proxy for response time)
	// Only for jobs that progressed past applied.
	var avgDays sql.NullFloat64
	if err := s.db.QueryRow(`
		SELECT AVG(julianday(updated_at) - julianday(applied_at))
		FROM jobs
		WHERE status NOT IN ('saved', 'applied')
		  AND updated_at != applied_at
	`).Scan(&avgDays); err != nil {
		return nil, fmt.Errorf("computing avg response time: %w", err)
	}
	if avgDays.Valid {
		stats.AvgResponseDays = avgDays.Float64
	}

	return stats, nil
}

// scanJobs scans multiple rows into a slice of JobApplication.
func scanJobs(rows *sql.Rows) ([]models.JobApplication, error) {
	var jobs []models.JobApplication
	for rows.Next() {
		var j models.JobApplication
		var status string
		var appliedAt, updatedAt string
		if err := rows.Scan(
			&j.ID, &j.Company, &j.Position, &j.URL,
			&status, &j.Salary, &j.Notes,
			&appliedAt, &updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning job row: %w", err)
		}
		j.Status = models.Status(status)
		j.AppliedAt, _ = time.Parse("2006-01-02 15:04:05", appliedAt)
		j.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
		// Try alternate parse with timezone info
		if j.AppliedAt.IsZero() {
			j.AppliedAt, _ = time.Parse(time.RFC3339, appliedAt)
		}
		if j.UpdatedAt.IsZero() {
			j.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// scanJob scans a single row into a JobApplication.
func scanJob(row *sql.Row) (*models.JobApplication, error) {
	var j models.JobApplication
	var status string
	var appliedAt, updatedAt string
	if err := row.Scan(
		&j.ID, &j.Company, &j.Position, &j.URL,
		&status, &j.Salary, &j.Notes,
		&appliedAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	j.Status = models.Status(status)
	j.AppliedAt, _ = time.Parse("2006-01-02 15:04:05", appliedAt)
	j.UpdatedAt, _ = time.Parse("2006-01-02 15:04:05", updatedAt)
	if j.AppliedAt.IsZero() {
		j.AppliedAt, _ = time.Parse(time.RFC3339, appliedAt)
	}
	if j.UpdatedAt.IsZero() {
		j.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
	}
	return &j, nil
}
