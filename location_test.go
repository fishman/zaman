package zaman

import (
	"testing"
	"time"
)

// The location must survive generation on the non-Gregorian calendars too,
// not just the handler's time.Date sites: SolarHijri.ToTime builds the
// returned time and must carry the caller's zone.
func TestSolarHijriLocation(t *testing.T) {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Skipf("zoneinfo unavailable: %v", err)
	}
	r, err := ParseIn("فردا", "fa", &Options{
		Now:      time.Date(2024, 1, 15, 9, 0, 0, 0, tokyo),
		Location: tokyo,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Tomorrow noon Tokyo: 25 Dey 1402. 12:00 +09:00 = 03:00 UTC.
	if want := "2024-01-16T12:00:00+09:00"; r.Time.Format(time.RFC3339) != want {
		t.Fatalf("Time = %s, want %s", r.Time.Format(time.RFC3339), want)
	}
}
