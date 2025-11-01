package utils

import (
	"errors"
	"fmt"
	"time"
)

// ParseDDMMYYYY parses date in DDMMYYYY format
func ParseDDMMYYYY(dateStr string) (time.Time, error) {
	if len(dateStr) != 8 {
		return time.Time{}, errors.New("date must be in DDMMYYYY format")
	}

	// Parse using time.Parse with the expected format: DDMMYYYY = "02012006"
	layout := "02012006"
	parsedDate, err := time.Parse(layout, dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format: %v", err)
	}

	return time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(), 0, 0, 0, 0, time.UTC), nil
}

// FormatDDMMYYYY formats date to DDMMYYYY format
func FormatDDMMYYYY(t time.Time) string {
	day := t.Day()
	month := int(t.Month())
	year := t.Year()
	return fmt.Sprintf("%02d%02d%04d", day, month, year)
}

// FormatYYYYMMDD formats date to YYYY-MM-DD format for database
func FormatYYYYMMDD(t time.Time) string {
	return t.Format("2006-01-02")
}

