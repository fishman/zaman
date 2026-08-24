package zaman

import (
	"testing"
	"time"
)

// enNow is a Monday 09:00 UTC.
var enNow = time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC)

func parseEn(t *testing.T, s string, opts *Options) *Result {
	t.Helper()
	if opts == nil {
		opts = &Options{Now: enNow}
	} else if opts.Now.IsZero() {
		opts.Now = enNow
	}
	r, err := ParseIn(s, "en", opts)
	if err != nil {
		t.Fatalf("ParseIn(%q): %v", s, err)
	}
	if r == nil {
		t.Fatalf("ParseIn(%q): no match", s)
	}
	return r
}

func TestEnCorpus(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		{"tomorrow at 10:30", time.Date(2024, 1, 16, 10, 30, 0, 0, time.UTC)},
		{"tomorrow at noon", time.Date(2024, 1, 16, 12, 0, 0, 0, time.UTC)},
		{"tomorrow at 10:30 pm", time.Date(2024, 1, 16, 22, 30, 0, 0, time.UTC)},
		{"today", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},
		{"yesterday", time.Date(2024, 1, 14, 12, 0, 0, 0, time.UTC)},
		{"tomorrow", time.Date(2024, 1, 16, 12, 0, 0, 0, time.UTC)},

		{"december 25", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},
		{"january 5", time.Date(2025, 1, 5, 12, 0, 0, 0, time.UTC)}, // past -> rollover
		{"january 5, 2024", time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC)},
		{"january", time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"5 january 2024", time.Date(2024, 1, 5, 12, 0, 0, 0, time.UTC)},
		{"12/25/2024", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},
		{"2024-12-25", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},

		{"next week", time.Date(2024, 1, 24, 12, 0, 0, 0, time.UTC)},
		{"last month", time.Date(2023, 12, 16, 12, 0, 0, 0, time.UTC)},
		{"next year", time.Date(2025, 7, 2, 12, 0, 0, 0, time.UTC)},
		{"in 2 weeks", time.Date(2024, 1, 29, 9, 0, 0, 0, time.UTC)},
		{"3 days ago", time.Date(2024, 1, 12, 9, 0, 0, 0, time.UTC)},
		{"2 weeks from now", time.Date(2024, 1, 29, 9, 0, 0, 0, time.UTC)},
		{"in 5 minutes", time.Date(2024, 1, 15, 9, 5, 0, 0, time.UTC)},

		{"friday", time.Date(2024, 1, 19, 12, 0, 0, 0, time.UTC)},
		{"next friday", time.Date(2024, 1, 26, 12, 0, 0, 0, time.UTC)},
		{"last friday", time.Date(2024, 1, 12, 12, 0, 0, 0, time.UTC)},
		{"monday", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},

		{"10:30", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
		{"5:00", time.Date(2024, 1, 16, 5, 0, 0, 0, time.UTC)}, // next occurrence
		{"10:30 pm", time.Date(2024, 1, 15, 22, 30, 0, 0, time.UTC)},
		{"in the morning", time.Date(2024, 1, 15, 6, 0, 0, 0, time.UTC)},
		{"at 10:30 in the morning", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		got := parseEn(t, c.in, nil)
		if !got.Time.Equal(c.want) {
			t.Errorf("%q = %v, want %v", c.in, got.Time, c.want)
		}
	}
}

func TestEnTextSpan(t *testing.T) {
	r := parseEn(t, "meet tomorrow at 10:30 ok", nil)
	if r.Text != "tomorrow at 10:30" || r.Start != 5 || r.End != len("meet tomorrow at 10:30") {
		t.Fatalf("Text=%q Start=%d End=%d", r.Text, r.Start, r.End)
	}
}

func TestEnGuessMode(t *testing.T) {
	r := parseEn(t, "next week", &Options{Now: enNow, Guess: GuessBegin})
	if want := time.Date(2024, 1, 21, 0, 0, 0, 0, time.UTC); !r.Time.Equal(want) {
		t.Fatalf("GuessBegin next week = %v, want %v", r.Time, want)
	}
	if r.Span.End.Sub(r.Span.Begin) != 7*24*time.Hour {
		t.Fatalf("next week span = %v..%v", r.Span.Begin, r.Span.End)
	}
}

func TestEnNoMatch(t *testing.T) {
	if r, err := ParseIn("hello there", "en", &Options{Now: enNow}); err != nil || r != nil {
		t.Fatalf("no-match: r=%v err=%v", r, err)
	}
}

func TestEnAmbiguousRange(t *testing.T) {
	late := time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC)
	// Default range 6: 10:30 already passed, so the PM occurrence wins.
	r := parseEn(t, "10:30", &Options{Now: late})
	if want := time.Date(2024, 1, 15, 22, 30, 0, 0, time.UTC); !r.Time.Equal(want) {
		t.Fatalf("default: 10:30 at 11:00 = %v, want %v", r.Time, want)
	}
	// Range 24: never consider PM; next occurrence is tomorrow AM.
	r = parseEn(t, "10:30", &Options{Now: late, AmbiguousTimeRange: 24})
	if want := time.Date(2024, 1, 16, 10, 30, 0, 0, time.UTC); !r.Time.Equal(want) {
		t.Fatalf("ambig 24: 10:30 at 11:00 = %v, want %v", r.Time, want)
	}
}
