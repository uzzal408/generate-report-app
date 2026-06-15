package excel

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/uzzal408/generateReportApp/internal/model"
	"github.com/xuri/excelize/v2"
)

// maxRowsPerSheet stays safely below Excel's hard limit of 1,048,576.
// When exceeded, a new sheet is created automatically.
const maxRowsPerSheet = 1_000_000

var digitSeq = regexp.MustCompile(`\d+`)

var reportHeaders = []interface{}{
	"Creation Time", "MSISDN", "Country Code", "Message Body",
	"Message Type", "Stakeholder", "Out Telco", "Call Type",
}

// Writer creates Excel report files in the configured output directory.
type Writer struct {
	outputPath string
}

func NewWriter(outputPath string) *Writer {
	return &Writer{outputPath: outputPath}
}

// File is an open Excel workbook being written in streaming mode.
// Call WriteRow for each record, then Save when done.
type File struct {
	f          *excelize.File
	sw         *excelize.StreamWriter
	filePath   string
	sheetNum   int // current sheet index (1-based)
	rowInSheet int // current row within the active sheet (1-based)
}

func (w *Writer) Create(requestID int64) (*File, error) {
	if err := os.MkdirAll(w.outputPath, 0755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", w.outputPath, err)
	}

	fileName := fmt.Sprintf("report_%d_%s.xlsx", requestID, time.Now().Format("20060102_150405"))
	filePath := filepath.Join(w.outputPath, fileName)

	f := excelize.NewFile()
	ef := &File{
		f:        f,
		filePath: filePath,
		sheetNum: 1,
	}

	if err := ef.activateSheet("Sheet1"); err != nil {
		f.Close()
		return nil, err
	}
	return ef, nil
}

// activateSheet sets up a StreamWriter for the named sheet and writes the header row.
func (ef *File) activateSheet(name string) error {
	var err error
	ef.sw, err = ef.f.NewStreamWriter(name)
	if err != nil {
		return fmt.Errorf("stream writer for %s: %w", name, err)
	}
	ef.rowInSheet = 0
	return ef.writeHeader()
}

func (ef *File) writeHeader() error {
	ef.rowInSheet++
	cell, _ := excelize.CoordinatesToCellName(1, ef.rowInSheet)
	return ef.sw.SetRow(cell, reportHeaders)
}

// WriteRow appends one record to the workbook, rolling over to a new sheet
// automatically when the current sheet reaches maxRowsPerSheet.
func (ef *File) WriteRow(rec model.OutboxRecord, maskMSISDN, maskSMS bool) error {
	if ef.rowInSheet >= maxRowsPerSheet {
		if err := ef.sw.Flush(); err != nil {
			return fmt.Errorf("flush sheet%d: %w", ef.sheetNum, err)
		}
		ef.sheetNum++
		sheetName := fmt.Sprintf("Sheet%d", ef.sheetNum)
		if _, err := ef.f.NewSheet(sheetName); err != nil {
			return fmt.Errorf("new sheet %s: %w", sheetName, err)
		}
		if err := ef.activateSheet(sheetName); err != nil {
			return err
		}
	}

	msisdn := rec.MSISDN.String
	if maskMSISDN && msisdn != "" {
		msisdn = MaskMSISDN(msisdn)
	}

	msgBody := rec.MsgBody.String
	if maskSMS && msgBody != "" {
		msgBody = MaskNumeric(msgBody)
	}

	creationTime := ""
	if rec.CreationTime.Valid {
		creationTime = rec.CreationTime.Time.Format("2006-01-02 15:04:05")
	}

	ef.rowInSheet++
	cell, _ := excelize.CoordinatesToCellName(1, ef.rowInSheet)
	return ef.sw.SetRow(cell, []interface{}{
		creationTime,
		msisdn,
		rec.CountryCode.String,
		msgBody,
		rec.MsgType.String,
		rec.RequestFrom.String,
		rec.OutTelco.String,
		rec.CallType.String,
	})
}

// Save flushes all streams and writes the workbook to disk. Returns the absolute file path.
func (ef *File) Save() (string, error) {
	if err := ef.sw.Flush(); err != nil {
		return "", fmt.Errorf("flush final sheet: %w", err)
	}
	if err := ef.f.SaveAs(ef.filePath); err != nil {
		return "", fmt.Errorf("save %s: %w", ef.filePath, err)
	}
	return ef.filePath, nil
}

func (ef *File) Close() {
	ef.f.Close()
}

// MaskMSISDN keeps the first 4 and last 3 characters, replacing everything
// in between with "*****". Example: 01780000408 → 0178*****408.
func MaskMSISDN(msisdn string) string {
	if len(msisdn) <= 7 {
		return strings.Repeat("*", len(msisdn))
	}
	return msisdn[:4] + "*****" + msisdn[len(msisdn)-3:]
}

// MaskNumeric replaces every sequence of digits in text with "***".
func MaskNumeric(text string) string {
	return digitSeq.ReplaceAllString(text, "***")
}
