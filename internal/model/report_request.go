package model

import (
	"database/sql"
	"time"
)

const (
	StatusPending    int8 = 0
	StatusSuccess    int8 = 1
	StatusFailed     int8 = 2
	StatusProcessing int8 = 3
)

type ReportRequest struct {
	ID                int64
	CompanyID         sql.NullInt32
	StakeholderName   sql.NullString
	MSISDN            sql.NullString
	SMSBody           sql.NullString
	FailedReason      sql.NullString
	FromDate          time.Time
	ToDate            time.Time
	IsSent            bool
	Status            int8
	IsDownloaded      bool
	FilePath          sql.NullString
	CreatedBy         int
	CreatedAt         time.Time
	IsMSISDNMask      bool
	IsSMSMask         bool
	IsForMail         bool
	ReportTable       sql.NullString
	TotalCount        sql.NullInt32
	TotalProcessCount sql.NullInt32
}
