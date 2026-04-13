package recruitment

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dslipak/pdf"
)

var (
	emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	phoneRegex = regexp.MustCompile(`\+?[\d\s\-\(\)]{7,15}\d`)
)

var knownSkills = []string{"Go", "Java", "Python", "Vue", "React", "Docker", "Kubernetes", "AWS", "SQL", "MySQL", "Compliance", "Recruiting"}

type ParsedData struct {
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Email     string   `json:"email"`
	Phone     string   `json:"phone"`
	Skills    []string `json:"skills"`
}

func (s *Service) processImportJob(jobID int64, storageRoot string) {
	ctx := context.Background()
	query := `SELECT id, blob_id, file_name FROM resume_import_items WHERE job_id = ? AND status = 'pending'`
	rows, err := s.db.SQL.QueryContext(ctx, query, jobID)
	if err != nil {
		log.Printf("Failed to fetch pending items for job %d: %v", jobID, err)
		s.updateJobStatus(ctx, jobID)
		return
	}
	defer rows.Close()

	type itemT struct {
		ID       int64
		BlobID   int64
		FileName string
	}
	var items []itemT
	for rows.Next() {
		var it itemT
		if err := rows.Scan(&it.ID, &it.BlobID, &it.FileName); err != nil {
			continue
		}
		items = append(items, it)
	}
	rows.Close()

	for _, item := range items {
		_, _ = s.db.SQL.ExecContext(ctx, `UPDATE resume_import_items SET status = 'processing' WHERE id = ?`, item.ID)

		var hash string
		err := s.db.SQL.QueryRowContext(ctx, `SELECT hash FROM file_blobs WHERE id = ?`, item.BlobID).Scan(&hash)
		if err != nil {
			s.markItemFailed(ctx, item.ID, "blob not found")
			continue
		}

		filePath := filepath.Join(storageRoot, "uploads", hash)

		var rawText string
		if strings.HasSuffix(strings.ToLower(item.FileName), ".pdf") {
			r, err := pdf.Open(filePath)
			if err != nil {
				s.markItemFailed(ctx, item.ID, "unreadable pdf")
				continue
			}
			var buf bytes.Buffer
			b, err := r.GetPlainText()
			if err == nil {
				buf.ReadFrom(b)
			}
			rawText = buf.String()
		} else {
			// For non-pdf files, try extracting purely by string heuristics or fallback to basic filename parsing
			rawText = item.FileName // basic fallback since only pdf is fully supported without external lib
		}

		parsed := extractData(rawText, item.FileName)
		dataBytes, _ := json.Marshal(parsed)

		_, _ = s.db.SQL.ExecContext(ctx, `UPDATE resume_import_items SET status = 'success', parsed_data_json = ? WHERE id = ?`, string(dataBytes), item.ID)
	}

	s.updateJobStatus(ctx, jobID)
}

func extractData(text string, filename string) ParsedData {
	pd := ParsedData{}

	emails := emailRegex.FindAllString(text, 1)
	if len(emails) > 0 {
		pd.Email = emails[0]
	}

	phones := phoneRegex.FindAllString(text, 1)
	if len(phones) > 0 {
		pd.Phone = strings.TrimSpace(phones[0])
	}

	// Simple heuristic for name from filename if nothing found
	nameParts := strings.Split(strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename)), " ")
	if len(nameParts) > 0 {
		pd.FirstName = nameParts[0]
		if len(nameParts) > 1 {
			pd.LastName = strings.Join(nameParts[1:], " ")
		}
	}

	for _, skill := range knownSkills {
		if strings.Contains(strings.ToLower(text), strings.ToLower(skill)) {
			pd.Skills = append(pd.Skills, skill)
		}
	}

	return pd
}

func (s *Service) markItemFailed(ctx context.Context, itemID int64, errMsg string) {
	s.db.SQL.ExecContext(ctx, `UPDATE resume_import_items SET status = 'failed', error_message = ? WHERE id = ?`, errMsg, itemID)
}

func (s *Service) updateJobStatus(ctx context.Context, jobID int64) {
	var total, parsed, failed int
	s.db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM resume_import_items WHERE job_id = ?`, jobID).Scan(&total)
	s.db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM resume_import_items WHERE job_id = ? AND status IN ('success', 'committed')`, jobID).Scan(&parsed)
	s.db.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM resume_import_items WHERE job_id = ? AND status = 'failed'`, jobID).Scan(&failed)

	status := "processing"
	if parsed+failed == total {
		status = "completed"
	}

	s.db.SQL.ExecContext(ctx, `UPDATE resume_import_jobs SET status = ?, parsed_count = ?, failed_count = ? WHERE id = ?`, status, parsed, failed, jobID)
}
