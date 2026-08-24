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
		{"前天", time.Date(2024, 1, 13, 12, 0, 0, 0, time.UTC)},
		{"大前天", time.Date(2024, 1, 12, 12, 0, 0, 0, time.UTC)},
		{"后天", time.Date(2024, 1, 17, 12, 0, 0, 0, time.UTC)},
		{"大后天", time.Date(2024, 1, 18, 12, 0, 0, 0, time.UTC)},

		{"星期五", time.Date(2024, 1, 19, 12, 0, 0, 0, time.UTC)},
		{"下周一", time.Date(2024, 1, 22, 12, 0, 0, 0, time.UTC)},

		{"三天后", time.Date(2024, 1, 18, 9, 0, 0, 0, time.UTC)},
		{"两天后", time.Date(2024, 1, 17, 9, 0, 0, 0, time.UTC)},
		{"下个月", time.Date(2024, 2, 15, 12, 0, 0, 0, time.UTC)},
		{"今年三月", time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)},
		{"明年三月", time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)},
		{"去年十二月", time.Date(2023, 12, 1, 12, 0, 0, 0, time.UTC)},

		{"两点半", time.Date(2024, 1, 16, 2, 30, 0, 0, time.UTC)},
		{"三点二十", time.Date(2024, 1, 16, 3, 20, 0, 0, time.UTC)},
		{"下午三点二十", time.Date(2024, 1, 15, 15, 20, 0, 0, time.UTC)},
		{"三点一刻", time.Date(2024, 1, 16, 3, 15, 0, 0, time.UTC)},

		{"半小时后", time.Date(2024, 1, 15, 9, 30, 0, 0, time.UTC)},
		{"半小时前", time.Date(2024, 1, 15, 8, 30, 0, 0, time.UTC)},
		{"十分钟后", time.Date(2024, 1, 15, 9, 10, 0, 0, time.UTC)},
		{"两小时后", time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC)},
		{"两个小时后", time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC)},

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
