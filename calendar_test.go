package zaman

import (
	"testing"
	"time"
)

// Anchor conversions from the jalaali-js documentation.
func TestJalaaliAnchors(t *testing.T) {
	if v := g2d(2016, 4, 11); v != 2457490 {
		t.Fatalf("g2d(2016,4,11) = %d, want 2457490", v)
	}
	if v := j2d(1395, 1, 23); v != 2457490 {
		t.Fatalf("j2d(1395,1,23) = %d, want 2457490", v)
	}
	if gy, gm, gd := d2g(2457490); gy != 2016 || gm != 4 || gd != 11 {
		t.Fatalf("d2g(2457490) = %d/%d/%d, want 2016/4/11", gy, gm, gd)
	}
	if jy, jm, jd := d2j(2457490); jy != 1395 || jm != 1 || jd != 23 {
		t.Fatalf("d2j(2457490) = %d/%d/%d, want 1395/1/23", jy, jm, jd)
	}
	if isLeapJalaali(1394) || !isLeapJalaali(1395) {
		t.Fatal("leap status wrong: 1394 common, 1395 leap")
	}
	if (SolarHijri{}).DaysInMonth(1394, 12) != 29 || (SolarHijri{}).DaysInMonth(1395, 12) != 30 {
		t.Fatal("Esfand length wrong")
	}
	want := time.Date(2016, 4, 11, 0, 0, 0, 0, time.UTC)
	if got := (SolarHijri{}).ToTime(1395, 1, 23, time.UTC); !got.Equal(want) {
		t.Fatalf("SolarHijri.ToTime(1395,1,23) = %v, want %v", got, want)
	}
}

// Every day of a century round-trips jalaali -> gregorian -> jalaali.
func TestJalaaliRoundTrip(t *testing.T) {
	for jy := 1300; jy <= 1400; jy++ {
		for jm := 1; jm <= 12; jm++ {
			for jd := 1; jd <= (SolarHijri{}).DaysInMonth(jy, jm); jd++ {
				gy, gm, gd := d2g(j2d(jy, jm, jd))
				jy2, jm2, jd2 := d2j(g2d(gy, gm, gd))
				if jy2 != jy || jm2 != jm || jd2 != jd {
					t.Fatalf("round trip %d/%d/%d -> %d/%d/%d -> %d/%d/%d", jy, jm, jd, gy, gm, gd, jy2, jm2, jd2)
				}
			}
		}
	}
}

// Known anchors and a round-trip sweep for the tabular Islamic calendar.
func TestIslamicAnchors(t *testing.T) {
	var c Islamic
	// Epoch: 1 Muharram 1 AH = 19 July 622 CE.
	if got := c.ToTime(1, 1, 1, time.UTC); !got.Equal(time.Date(622, 7, 19, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("epoch = %v, want 622-07-19", got)
	}
	// Common anchor: 1 Muharram 1445 AH = 19 July 2023.
	if got := c.ToTime(1445, 1, 1, time.UTC); !got.Equal(time.Date(2023, 7, 19, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("1445-01-01 = %v, want 2023-07-19", got)
	}
	if !isIslamicLeap(1445) || c.DaysInMonth(1445, 12) != 30 {
		t.Fatal("1445 must be a leap year with a 30-day Dhu al-Hijjah")
	}
	if y, m, d := c.FromTime(time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)); y != 1445 || m != 7 || d != 4 {
		t.Fatalf("2024-01-15 = %d/%d/%d, want 1445/7/4", y, m, d)
	}
}

// Every day of a 30-year cycle round-trips islamic -> gregorian -> islamic.
func TestIslamicRoundTrip(t *testing.T) {
	for iy := 1400; iy <= 1500; iy++ {
		for im := 1; im <= 12; im++ {
			for id := 1; id <= (Islamic{}).DaysInMonth(iy, im); id++ {
				gy, gm, gd := d2g(islamicToJdn(iy, im, id))
				iy2, im2, id2 := jdnToIslamic(g2d(gy, gm, gd))
				if iy2 != iy || im2 != im || id2 != id {
					t.Fatalf("round trip %d/%d/%d -> %d/%d/%d -> %d/%d/%d", iy, im, id, gy, gm, gd, iy2, im2, id2)
				}
			}
		}
	}
}
