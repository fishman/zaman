package zaman

import (
	"testing"
	"time"
)

// zhNow is Monday 2024-01-15 09:00 UTC.
var zhNow = time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC)

func parseZh(t *testing.T, s string, opts *Options) *Result {
	t.Helper()
	if opts == nil {
		opts = &Options{Now: zhNow}
	} else if opts.Now.IsZero() {
		opts.Now = zhNow
	}
	r, err := ParseIn(s, "zh", opts)
	if err != nil {
		t.Fatalf("ParseIn(%q): %v", s, err)
	}
	if r == nil {
		t.Fatalf("ParseIn(%q): no match", s)
	}
	return r
}

func TestZhCorpus(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		{"明天下午三点", time.Date(2024, 1, 16, 15, 0, 0, 0, time.UTC)},
		{"下午三点", time.Date(2024, 1, 15, 15, 0, 0, 0, time.UTC)},
		{"三点半", time.Date(2024, 1, 16, 3, 30, 0, 0, time.UTC)},
		{"今天", time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)},
		{"昨天", time.Date(2024, 1, 14, 12, 0, 0, 0, time.UTC)},

		{"星期五", time.Date(2024, 1, 19, 12, 0, 0, 0, time.UTC)},
		{"下周一", time.Date(2024, 1, 22, 12, 0, 0, 0, time.UTC)},

		{"三天后", time.Date(2024, 1, 18, 9, 0, 0, 0, time.UTC)},
		{"下个月", time.Date(2024, 2, 15, 12, 0, 0, 0, time.UTC)},

		{"2024年12月25日", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},
		{"十二月二十五日", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},
		{"2024-12-25", time.Date(2024, 12, 25, 12, 0, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		got := parseZh(t, c.in, nil)
		if !got.Time.Equal(c.want) {
			t.Errorf("%q = %v, want %v", c.in, got.Time, c.want)
		}
	}
}

func TestZhTextSpan(t *testing.T) {
	r := parseZh(t, "我们明天下午三点见", nil)
	want := "明天下午三点"
	if r.Text != want || r.Start != 6 || r.End != 24 {
		t.Fatalf("Text=%q Start=%d End=%d", r.Text, r.Start, r.End)
	}
}

func TestZhNoMatch(t *testing.T) {
	if r, err := ParseIn("你好世界", "zh", &Options{Now: zhNow}); err != nil || r != nil {
		t.Fatalf("no-match: r=%v err=%v", r, err)
	}
}
