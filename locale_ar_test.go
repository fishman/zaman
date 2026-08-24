package zaman

import (
	"testing"
	"time"
)

// arNow is Monday 2024-01-15 09:00 UTC, hijri 1445-07-04.
var arNow = time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC)

func parseAr(t *testing.T, s string, opts *Options) *Result {
	t.Helper()
	if opts == nil {
		opts = &Options{Now: arNow}
	} else if opts.Now.IsZero() {
		opts.Now = arNow
	}
	r, err := ParseIn(s, "ar", opts)
	if err != nil {
		t.Fatalf("ParseIn(%q): %v", s, err)
	}
	if r == nil {
		t.Fatalf("ParseIn(%q): no match", s)
	}
	return r
}

func TestArCorpus(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		{"غدا في الساعة ١٠:٣٠", time.Date(2024, 1, 16, 10, 30, 0, 0, time.UTC)},
		{"اليوم", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},
		{"أمس", time.Date(2024, 1, 14, 12, 0, 0, 0, time.UTC)},

		{"١٠:٣٠", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
		{"الساعة ١٠ م", time.Date(2024, 1, 15, 22, 0, 0, 0, time.UTC)},

		{"الجمعة", time.Date(2024, 1, 19, 12, 0, 0, 0, time.UTC)},
		{"السبت", time.Date(2024, 1, 20, 12, 0, 0, 0, time.UTC)},
		{"الأسبوع القادم", time.Date(2024, 1, 24, 12, 0, 0, 0, time.UTC)},

		{"بعد أسبوع", time.Date(2024, 1, 22, 9, 0, 0, 0, time.UTC)},
		{"قبل يوم", time.Date(2024, 1, 14, 9, 0, 0, 0, time.UTC)},

		// hijri dates
		{"رمضان ١٥", time.Date(2024, 3, 25, 12, 0, 0, 0, time.UTC)},    // 1445-09-15, future
		{"١٥ محرم ١٤٤٥", time.Date(2023, 8, 2, 12, 0, 0, 0, time.UTC)}, // 1445-01-15
		{"١٥/٠١/١٤٤٥", time.Date(2023, 8, 2, 12, 0, 0, 0, time.UTC)},   // DMY
	}
	for _, c := range cases {
		got := parseAr(t, c.in, nil)
		if !got.Time.Equal(c.want) {
			t.Errorf("%q = %v, want %v", c.in, got.Time, c.want)
		}
	}
}

func TestArTextSpan(t *testing.T) {
	r := parseAr(t, "موعد غدا الساعة ١٠:٣٠ من فضلك", nil)
	want := "غدا الساعة ١٠:٣٠"
	if r.Text != want || r.Start != 9 || r.End != 38 {
		t.Fatalf("Text=%q Start=%d End=%d", r.Text, r.Start, r.End)
	}
}

func TestArNoMatch(t *testing.T) {
	if r, err := ParseIn("مرحبا بالعالم", "ar", &Options{Now: arNow}); err != nil || r != nil {
		t.Fatalf("no-match: r=%v err=%v", r, err)
	}
}
