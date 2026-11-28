package util

import (
	"testing"
	"time"
)

func TestValidateDate(t *testing.T) {
	besok := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	kemarin := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"besok", besok, false},
		{"hari ini", time.Now().Format("2006-01-02"), false},
		{"masa lalu", kemarin, true},
		{"tanggal tidak ada", "2026-02-30", true},
		{"bulan tidak ada", "2026-13-01", true},
		{"format salah", "2026-1-02", true},
		{"kosong", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDate(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateDate(%q) = %v, ingin error %v", tc.value, err, tc.wantErr)
			}
		})
	}
}

func TestValidateTime(t *testing.T) {
	cases := []struct {
		name       string
		start, end string
		wantErr    bool
	}{
		{"satu jam", "08:00", "09:00", false},
		{"setengah jam lebih", "09:00", "10:30", false},
		{"selesai sebelum mulai", "10:00", "09:00", true},
		{"sama", "08:00", "08:00", true},
		{"format mulai salah", "8:00", "09:00", true},
		{"format selesai salah", "08:00", "9:00", true},
		{"jam tidak ada", "25:00", "26:00", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTime(tc.start, tc.end)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateTime(%q, %q) = %v, ingin error %v", tc.start, tc.end, err, tc.wantErr)
			}
		})
	}
}
