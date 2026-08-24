package zaman

import (
	"testing"
	"time"
)

// faNow is Monday 2024-01-15 09:00 UTC, jalaali 1402-10-25.
var faNow = time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC)

func parseFa(t *testing.T, s string, opts *Options) *Result {
	t.Helper()
	if opts == nil {
		opts = &Options{Now: faNow}
	} else if opts.Now.IsZero() {
		opts.Now = faNow
	}
	r, err := ParseIn(s, "fa", opts)
	if err != nil {
		t.Fatalf("ParseIn(%q): %v", s, err)
	}
	if r == nil {
		t.Fatalf("ParseIn(%q): no match", s)
	}
	return r
}

func TestFaCorpus(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		{"فردا ساعت ۱۰:۳۰", time.Date(2024, 1, 16, 10, 30, 0, 0, time.UTC)},
		{"فردا ساعت ۲ ب.ظ", time.Date(2024, 1, 16, 14, 0, 0, 0, time.UTC)},
		{"امروز", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},
		{"دیروز", time.Date(2024, 1, 14, 12, 0, 0, 0, time.UTC)},

		{"۱۰:۳۰", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
		{"۱۰:۳۰ ب.ظ", time.Date(2024, 1, 15, 22, 30, 0, 0, time.UTC)},

		{"یکشنبه", time.Date(2024, 1, 21, 12, 0, 0, 0, time.UTC)},
		{"پنجشنبه", time.Date(2024, 1, 18, 12, 0, 0, 0, time.UTC)},
		{"دوشنبه", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},
		{"هفته آینده", time.Date(2024, 1, 23, 12, 0, 0, 0, time.UTC)},

		{"۲ هفته پیش", time.Date(2024, 1, 1, 9, 0, 0, 0, time.UTC)},
		{"۲ هفته بعد", time.Date(2024, 1, 29, 9, 0, 0, 0, time.UTC)},
		{"۲ ساعت پیش", time.Date(2024, 1, 15, 7, 0, 0, 0, time.UTC)},

		// jalaali dates
		{"بهمن ۲۰", time.Date(2024, 2, 9, 12, 0, 0, 0, time.UTC)},         // 1402-11-20, future
		{"فروردین ۱۵", time.Date(2024, 4, 3, 12, 0, 0, 0, time.UTC)},      // rolled to 1403-01-15
		{"فروردین ۱۵ ۱۴۰۳", time.Date(2024, 4, 3, 12, 0, 0, 0, time.UTC)}, // explicit year
		{"۱۴۰۳-۰۴-۱۵", time.Date(2024, 7, 5, 12, 0, 0, 0, time.UTC)},      // ISO YMD
	}
	for _, c := range cases {
		got := parseFa(t, c.in, nil)
		if !got.Time.Equal(c.want) {
			t.Errorf("%q = %v, want %v", c.in, got.Time, c.want)
		}
	}
}

func TestFaTextSpan(t *testing.T) {
	r := parseFa(t, "ملاقات فردا ساعت ۱۰:۳۰ لطفا", nil)
	want := "فردا ساعت ۱۰:۳۰"
	if r.Text != want || r.Start != 13 || r.End != 40 {
		t.Fatalf("Text=%q Start=%d End=%d", r.Text, r.Start, r.End)
	}
}

func TestFaNoMatch(t *testing.T) {
	if r, err := ParseIn("سلام رفقا", "fa", &Options{Now: faNow}); err != nil || r != nil {
		t.Fatalf("no-match: r=%v err=%v", r, err)
	}
}
