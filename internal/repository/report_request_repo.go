package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/uzzal408/generateReportApp/internal/model"
)

type ReportRequestRepo struct {
	db *sql.DB
}

func NewReportRequestRepo(db *sql.DB) *ReportRequestRepo {
	return &ReportRequestRepo{db: db}
}

func (r *ReportRequestRepo) FetchPending() ([]*model.ReportRequest, error) {
	const q = `
		SELECT id, company_id, stakeholder_name, msisdn, sms_body, failed_reason,
		       from_date, to_date, is_sent, status, is_downloaded, file_path,
		       created_by, created_at, is_msisdn_mask, is_sms_mask, is_for_mail,
		       report_table, total_count, total_process_count
		FROM report_requests
		WHERE status = 0
		ORDER BY id ASC`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query pending: %w", err)
	}
	defer rows.Close()

	var list []*model.ReportRequest
	for rows.Next() {
		req := &model.ReportRequest{}
		if err := rows.Scan(
			&req.ID, &req.CompanyID, &req.StakeholderName, &req.MSISDN,
			&req.SMSBody, &req.FailedReason, &req.FromDate, &req.ToDate,
			&req.IsSent, &req.Status, &req.IsDownloaded, &req.FilePath,
			&req.CreatedBy, &req.CreatedAt, &req.IsMSISDNMask, &req.IsSMSMask,
			&req.IsForMail, &req.ReportTable, &req.TotalCount, &req.TotalProcessCount,
		); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		list = append(list, req)
	}
	return list, rows.Err()
}

// Claim atomically transitions a row from status 0 → 3 (processing).
// Returns false if another worker already claimed the row.
func (r *ReportRequestRepo) Claim(id int64) (bool, error) {
	res, err := r.db.Exec(
		"UPDATE report_requests SET status = 3 WHERE id = ? AND status = 0", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (r *ReportRequestRepo) UpdateProcessCount(id int64, count int) error {
	_, err := r.db.Exec(
		"UPDATE report_requests SET total_process_count = ? WHERE id = ?", count, id)
	return err
}

func (r *ReportRequestRepo) MarkSuccess(id int64, filePath string, totalRows int) error {
	_, err := r.db.Exec(`
		UPDATE report_requests
		SET status = 1, file_path = ?, total_count = ?, total_process_count = ?
		WHERE id = ?`,
		filePath, totalRows, totalRows, id)
	return err
}

func (r *ReportRequestRepo) MarkFailed(id int64, reason string) error {
	_, err := r.db.Exec(`
		UPDATE report_requests
		SET status = 2, failed_reason = ?
		WHERE id = ?`,
		reason, id)
	return err
}

// RecoverStuck resets records that have been in "processing" status longer than
// the given duration back to pending, handling app crashes gracefully.
func (r *ReportRequestRepo) RecoverStuck(olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	_, err := r.db.Exec(`
		UPDATE report_requests
		SET status = 0
		WHERE status = 3 AND updated_at < ?`,
		cutoff)
	return err
}
