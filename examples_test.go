package zaman_test

import (
	"fmt"
	"time"

	"github.com/fishman/zaman"
)

// ExampleParse auto-detects the locale from the input.
func ExampleParse() {
	r, err := zaman.Parse("tomorrow at 10:30", &zaman.Options{
		Now: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Time.UTC().Format(time.RFC3339))
	// Output: 2024-01-16T10:30:00Z
}

// ExampleParse_locale pins the locale through Options instead of ParseIn.
func ExampleParse_locale() {
	r, err := zaman.Parse("فردا ساعت ۱۰:۳۰", &zaman.Options{
		Now:    time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		Locale: "fa",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Locale, r.Time.UTC().Format(time.RFC3339))
	// Output: fa 2024-01-16T10:30:00Z
}

// ExampleParseIn forces a locale and skips detection.
func ExampleParseIn() {
	r, err := zaman.ParseIn("下周三", "zh", &zaman.Options{
		Now: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC), // Monday
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Time.UTC().Format(time.RFC3339))
	// Output: 2024-01-24T12:00:00Z
}

// ExampleParse_location resolves the result in a caller-specified timezone.
func ExampleParse_location() {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		fmt.Println(err)
		return
	}
	r, err := zaman.Parse("tuesday", &zaman.Options{
		Now:      time.Date(2024, 1, 15, 9, 0, 0, 0, tokyo), // Monday
		Location: tokyo,
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Time.Format(time.RFC3339))
	// Output: 2024-01-16T12:00:00+09:00
}

// ExampleResult shows the matched substring and offsets, for stripping a
// recognized phrase out of a sentence.
func ExampleResult() {
	r, err := zaman.Parse("meet me tomorrow at 10:30 in the lobby", &zaman.Options{
		Now: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%q %d-%d\n", r.Text, r.Start, r.End)
	// Output: "tomorrow at 10:30" 8-25
}
