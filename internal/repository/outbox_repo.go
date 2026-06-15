package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/uzzal408/generateReportApp/internal/model"
)

type OutboxRepo struct {
	db *sql.DB
}

func NewOutboxRepo(db *sql.DB) *OutboxRepo {
	return &OutboxRepo{db: db}
}

// Count returns the total rows matching the filter. Used for progress tracking.
func (r *OutboxRepo) Count(table string, stakeholders []string, from, to time.Time) (int, error) {
	ph, args := buildStakeholderArgs(stakeholders)
	args = append(args, from, to)

	q := fmt.Sprintf(
		"SELECT COUNT(*) FROM `%s` WHERE request_from IN (%s) AND creation_time BETWEEN ? AND ?",
		table, ph,
	)

	var n int
	if err := r.db.QueryRow(q, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count %s: %w", table, err)
	}
	return n, nil
}

// FetchChunk retrieves a page of records using cursor-based pagination (oid > lastOID).
// This avoids the O(offset) cost of LIMIT/OFFSET on large tables.
func (r *OutboxRepo) FetchChunk(
	table string,
	stakeholders []string,
	from, to time.Time,
	lastOID int64,
	limit int,
) ([]model.OutboxRecord, error) {
	ph, args := buildStakeholderArgs(stakeholders)
	args = append(args, from, to, lastOID, limit)

	q := fmt.Sprintf(
		"SELECT oid, creation_time, msisdn, country_code, msg_body, msg_type, "+
			"request_from, out_telco, call_type "+
			"FROM `%s` "+
			"WHERE request_from IN (%s) "+
			"AND creation_time BETWEEN ? AND ? "+
			"AND oid > ? "+
			"ORDER BY oid ASC "+
			"LIMIT ?",
		table, ph,
	)

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch chunk from %s: %w", table, err)
	}
	defer rows.Close()

	records := make([]model.OutboxRecord, 0, limit)
	for rows.Next() {
		var rec model.OutboxRecord
		if err := rows.Scan(
			&rec.OID, &rec.CreationTime, &rec.MSISDN, &rec.CountryCode,
			&rec.MsgBody, &rec.MsgType, &rec.RequestFrom, &rec.OutTelco, &rec.CallType,
		); err != nil {
			return nil, fmt.Errorf("scan outbox: %w", err)
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

func buildStakeholderArgs(names []string) (placeholders string, args []interface{}) {
	ph := make([]string, len(names))
	args = make([]interface{}, len(names))
	for i, n := range names {
		ph[i] = "?"
		args[i] = n
	}
	return strings.Join(ph, ","), args
}
