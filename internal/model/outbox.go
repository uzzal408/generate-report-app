package model

import "database/sql"

type OutboxRecord struct {
	OID          int64
	CreationTime sql.NullTime
	MSISDN       sql.NullString
	CountryCode  sql.NullString
	MsgBody      sql.NullString
	MsgType      sql.NullString
	RequestFrom  sql.NullString
	OutTelco     sql.NullString
	CallType     sql.NullString
}
