package service

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/uzzal408/generateReportApp/internal/excel"
	"github.com/uzzal408/generateReportApp/internal/model"
	"github.com/uzzal408/generateReportApp/internal/repository"
)

type Service struct {
	reportRepo *repository.ReportRequestRepo
	outboxRepo *repository.OutboxRepo
	writer     *excel.Writer
	chunkSize  int
}

func New(
	reportRepo *repository.ReportRequestRepo,
	outboxRepo *repository.OutboxRepo,
	writer *excel.Writer,
	chunkSize int,
) *Service {
	return &Service{
		reportRepo: reportRepo,
		outboxRepo: outboxRepo,
		writer:     writer,
		chunkSize:  chunkSize,
	}
}

// ProcessPending fetches all status=0 requests and generates a report for each.
// Each request is claimed atomically before processing to support concurrent workers.
func (s *Service) ProcessPending() error {
	requests, err := s.reportRepo.FetchPending()
	if err != nil {
		return fmt.Errorf("fetch pending: %w", err)
	}

	for _, req := range requests {
		claimed, err := s.reportRepo.Claim(req.ID)
		if err != nil {
			log.Printf("[WARN] claim id=%d: %v", req.ID, err)
			continue
		}
		if !claimed {
			continue // another worker claimed it between SELECT and UPDATE
		}
		if err := s.generate(req); err != nil {
			log.Printf("[ERROR] report id=%d: %v", req.ID, err)
		}
	}
	return nil
}

// RecoverStuck resets status=3 records older than the given duration back to pending,
// so they are retried after an app crash.
func (s *Service) RecoverStuck(timeout time.Duration) {
	if err := s.reportRepo.RecoverStuck(timeout); err != nil {
		log.Printf("[WARN] recover stuck: %v", err)
	}
}

func (s *Service) generate(req *model.ReportRequest) error {
	log.Printf("[INFO] generating report id=%d stakeholder=%q from=%s to=%s",
		req.ID, req.StakeholderName.String,
		req.FromDate.Format("2006-01-02 15:04:05"), req.ToDate.Format("2006-01-02 15:04:05"))

	stakeholders := parseStakeholders(req.StakeholderName.String)
	if len(stakeholders) == 0 {
		return s.markFailed(req.ID, "stakeholder_name is empty")
	}

	table := resolveTable(req)
	if !validTableName(table) {
		return s.markFailed(req.ID, fmt.Sprintf("invalid report_table value: %q", table))
	}

	// Get total count for progress visibility (non-fatal if it fails).
	totalCount, err := s.outboxRepo.Count(table, stakeholders, req.FromDate, req.ToDate)
	if err != nil {
		log.Printf("[WARN] count id=%d: %v", req.ID, err)
	}
	log.Printf("[INFO] report id=%d estimated_rows=%d", req.ID, totalCount)

	ef, err := s.writer.Create(req.ID)
	if err != nil {
		return s.markFailed(req.ID, fmt.Sprintf("create excel: %v", err))
	}
	defer ef.Close()

	processed, lastOID := 0, int64(0)

	for {
		chunk, err := s.outboxRepo.FetchChunk(table, stakeholders, req.FromDate, req.ToDate, lastOID, s.chunkSize)
		if err != nil {
			_ = s.markFailed(req.ID, fmt.Sprintf("fetch chunk after oid=%d: %v", lastOID, err))
			return err
		}
		if len(chunk) == 0 {
			break
		}

		for i := range chunk {
			if err := ef.WriteRow(chunk[i], req.IsMSISDNMask, req.IsSMSMask); err != nil {
				_ = s.markFailed(req.ID, fmt.Sprintf("write row oid=%d: %v", chunk[i].OID, err))
				return err
			}
		}

		lastOID = chunk[len(chunk)-1].OID
		processed += len(chunk)

		if err := s.reportRepo.UpdateProcessCount(req.ID, processed); err != nil {
			log.Printf("[WARN] update process_count id=%d: %v", req.ID, err)
		}
		log.Printf("[INFO] report id=%d progress=%d/%d", req.ID, processed, totalCount)

		if len(chunk) < s.chunkSize {
			break
		}
	}

	filePath, err := ef.Save()
	if err != nil {
		return s.markFailed(req.ID, fmt.Sprintf("save excel: %v", err))
	}

	if err := s.reportRepo.MarkSuccess(req.ID, filePath, processed); err != nil {
		return fmt.Errorf("mark success id=%d: %w", req.ID, err)
	}

	log.Printf("[INFO] report id=%d complete file=%s rows=%d", req.ID, filePath, processed)
	return nil
}

func (s *Service) markFailed(id int64, reason string) error {
	if err := s.reportRepo.MarkFailed(id, reason); err != nil {
		log.Printf("[WARN] mark_failed id=%d db_err: %v", id, err)
	}
	return fmt.Errorf("report id=%d failed: %s", id, reason)
}

func resolveTable(req *model.ReportRequest) string {
	if req.ReportTable.Valid && strings.TrimSpace(req.ReportTable.String) != "" {
		return strings.TrimSpace(req.ReportTable.String)
	}
	return "outbox"
}

// parseStakeholders splits a comma-separated string and trims whitespace.
// "SSL, SSLW , MNP" → ["SSL", "SSLW", "MNP"]
func parseStakeholders(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// validTableName ensures only safe identifiers reach the SQL query formatter.
func validTableName(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}
