package util

import (
	"errors"
	"time"
)

func ValidateDate(date string) error {
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil || parsed.Format("2006-01-02") != date {
		return errors.New("format tanggal harus YYYY-MM-DD dan tanggal harus valid")
	}
	if date < time.Now().Format("2006-01-02") {
		return errors.New("tanggal tidak boleh di masa lalu")
	}
	return nil
}

func ValidateTime(start, end string) error {
	startTime, err := time.Parse("15:04", start)
	if err != nil || startTime.Format("15:04") != start {
		return errors.New("format jam mulai salah")
	}

	endTime, err := time.Parse("15:04", end)
	if err != nil || endTime.Format("15:04") != end {
		return errors.New("format jam selesai salah")
	}

	if !endTime.After(startTime) {
		return errors.New("jam selesai harus setelah jam mulai")
	}

	return nil
}
