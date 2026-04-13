package recruitment

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/yoni/pharma-compliance-platform/internal/auth"
)

type ImportJob struct {
	ID           int64        `json:"id"`
	Status       string       `json:"status"`
	TotalResumes int          `json:"totalResumes"`
	ParsedCount  int          `json:"parsedCount"`
	FailedCount  int          `json:"failedCount"`
	Items        []ImportItem `json:"items,omitempty"`
}

type ImportItem struct {
	ID             int64  `json:"id"`
	BlobID         int64  `json:"blobId"`
	FileName       string `json:"fileName"`
	Status         string `json:"status"`
	ParsedDataJSON string `json:"parsedDataJson"`
	ErrorMessage   string `json:"errorMessage"`
}

type ImportBlobRef struct {
	BlobID   int64
	FileName string
}

func (s *Service) CreateImportJob(ctx context.Context, user *auth.SessionUser, blobs []ImportBlobRef, storageRoot string) (*ImportJob, error) {
	if !canManageRecruitment(user) {
		return nil, auth.ErrUnauthorized
	}

	tx, err := s.db.SQL.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `INSERT INTO resume_import_jobs (institution_id, department_id, team_id, total_resumes, created_by) VALUES (?, ?, ?, ?, ?)`
	res, err := tx.ExecContext(ctx, query, user.Institution.ID, user.Department.ID, user.Team.ID, len(blobs), user.Username)
	if err != nil {
		return nil, err
	}

	jobID, _ := res.LastInsertId()

	for _, blob := range blobs {
		_, err := tx.ExecContext(ctx, `INSERT INTO resume_import_items (job_id, blob_id, file_name) VALUES (?, ?, ?)`, jobID, blob.BlobID, blob.FileName)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Kick off background worker
	go s.processImportJob(jobID, storageRoot)

	return &ImportJob{
		ID:           jobID,
		Status:       "pending",
		TotalResumes: len(blobs),
	}, nil
}

func (s *Service) GetImportJob(ctx context.Context, user *auth.SessionUser, jobID int64) (*ImportJob, error) {
	if !canManageRecruitment(user) {
		return nil, auth.ErrUnauthorized
	}

	var job ImportJob
	err := s.db.SQL.QueryRowContext(ctx, `SELECT id, status, total_resumes, parsed_count, failed_count FROM resume_import_jobs WHERE id = ? AND institution_id = ?`, jobID, user.Institution.ID).Scan(
		&job.ID, &job.Status, &job.TotalResumes, &job.ParsedCount, &job.FailedCount,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("job not found")
		}
		return nil, err
	}

	rows, err := s.db.SQL.QueryContext(ctx, `SELECT id, blob_id, file_name, status, COALESCE(parsed_data_json, ''), COALESCE(error_message, '') FROM resume_import_items WHERE job_id = ?`, jobID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var it ImportItem
			rows.Scan(&it.ID, &it.BlobID, &it.FileName, &it.Status, &it.ParsedDataJSON, &it.ErrorMessage)
			job.Items = append(job.Items, it)
		}
	}

	return &job, nil
}

func (s *Service) CommitImportItem(ctx context.Context, user *auth.SessionUser, itemID int64, input CandidateInput) (*Candidate, error) {
	if !canManageRecruitment(user) {
		return nil, auth.ErrUnauthorized
	}
	// Verify it's ready
	var jobID int64
	var status string
	err := s.db.SQL.QueryRowContext(ctx, `SELECT job_id, status FROM resume_import_items WHERE id = ?`, itemID).Scan(&jobID, &status)
	if err != nil {
		return nil, err
	}

	if status != "success" && status != "failed" {
		return nil, errors.New("item not ready to commit")
	}

	candidate, _, err := s.CreateCandidate(ctx, user, input)
	if err != nil {
		if err == ErrDuplicateCandidate {
			return nil, err
		}
		return nil, fmt.Errorf("failed to create candidate: %w", err)
	}

	// link candidate in file references (mocked link)
	s.db.SQL.ExecContext(ctx, `UPDATE resume_import_items SET status = 'committed' WHERE id = ?`, itemID)

	s.updateJobStatus(ctx, jobID)

	return candidate, nil
}
