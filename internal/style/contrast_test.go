package style

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestContrast(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#000000", 21},
		{"#5c4a00", "#5c4a00", 1},
		{"#777777", "#888888", 1.26},
	} {
		if got := contrast(c.a, c.b); math.Abs(got-c.want) > 0.005 {
			t.Errorf("contrast(%s, %s) = %.3f, want %.2f", c.a, c.b, got, c.want)
		}
	}
}

// The wanted values are what Chromium paints for the same color-mix().
func TestMix_MatchesChromium(t *testing.T) {
	for _, c := range []struct {
		a, b  string
		share float64
		want  string
	}{
		{"#ff0000", "#0000ff", 0.55, "#985398"},
		{"#000000", "#fefdfa", 0.55, "#555453"},
		{"#fff4cc", "#fefdfa", 0.55, "#fff8e1"},
		{"#00ff00", "#ff00ff", 0.55, "#bebcab"},
		{"#eeeeee", "#111111", 0.79, "#b9b9b9"},
		{"#0000ff", "#ffff00", 0.79, "#0b6ceb"},
	} {
		got, want := linear(mix(c.a, c.b, c.share)), linear(c.want)
		for i := range got {
			if math.Abs(srgb(got[i])-srgb(want[i])) > 1.01 {
				t.Errorf("mix(%s, %s, %v) = %s, Chromium paints %s", c.a, c.b, c.share, mix(c.a, c.b, c.share), c.want)
				break
			}
		}
	}
}

// srgb is a linear-light channel as 0–255.
func srgb(v float64) float64 {
	if v <= 0.0031308 {
		return 255 * 12.92 * v
	}
	return 255 * (1.055*math.Pow(v, 1/2.4) - 0.055)
}

// The check copies these from theme.css and css.go; a change there has to be
// made here too.
func TestContrast_CopiesMatchTheStylesheet(t *testing.T) {
	theme, err := os.ReadFile("../web/static/theme.css")
	if err != nil {
		t.Fatalf("read theme.css: %v", err)
	}
	for _, want := range []string{
		"--ink-soft: oklch(0.42 0.012 90);", // inkSoft
		"--tint: color-mix(in oklab, var(--s-bg) 55%, var(--s-sheet));",
	} {
		if !strings.Contains(string(theme), want) {
			t.Errorf("theme.css no longer has %q", want)
		}
	}
	if want := "var(--s-text) 79%, var(--s-sheet)"; !strings.Contains(textSoft, want) {
		t.Errorf("textSoft = %q, want it to hold %q", textSoft, want)
	}
}

func one(slot, hex string) Style {
	return Style{Colors: map[string]string{slot: hex}}
}

func TestUnreadable(t *testing.T) {
	for moodKey := range moods {
		if (Style{}).unreadableIn(moodKey) {
			t.Errorf("the default style is unreadable under %q", moodKey)
		}
		if (Style{OwnMoodBox: true}).unreadableIn(moodKey) {
			t.Errorf("the default style with OwnMoodBox is unreadable under %q", moodKey)
		}
	}
	for name, st := range map[string]Style{
		"grey on grey": {Colors: map[string]string{"text": "#777777", "sheet": "#888888"}},
		"paper links":  one("link", paper),
		"black behind": one("bg", "#000000"),
	} {
		if !st.Unreadable() {
			t.Errorf("%s: Unreadable() = false, want true", name)
		}
	}
	// A dark page with light text: readable only because the soft text
	// follows Texto and Hoja, as [Style.CSS] writes it.
	dark := Style{Colors: map[string]string{
		"bg": "#000000", "sheet": "#111111", "text": "#eeeeee",
		"link": "#99ccff", "name": "#ffcc00", "barbg": "#333333", "barfg": "#ffffff",
	}}
	if dark.Unreadable() {
		t.Error("light text on a dark page: Unreadable() = true, want false")
	}
}

// A Links of #696969 is readable on the identity-band tint under every mood
// but perdido, whose tint is the darkest.
func TestUnreadable_OneMoodIsEnough(t *testing.T) {
	st := one("link", "#696969")
	var bad []string
	for moodKey := range moods {
		if st.unreadableIn(moodKey) {
			bad = append(bad, moodKey)
		}
	}
	if len(bad) != 1 || bad[0] != "perdido" {
		t.Fatalf("unreadable under %v, want only perdido", bad)
	}
	if !st.Unreadable() {
		t.Error("Unreadable() = false, want true: one mood is enough")
	}
}

// Each of these fails on one pair only, so dropping that pair fails the test.
// Text on sheet has no case of its own: whatever fails it fails the soft text
// on sheet too.
func TestUnreadable_EachPair(t *testing.T) {
	for pair, st := range map[string]Style{
		"soft text on sheet": {Colors: map[string]string{"sheet": "#bebebe", "text": "#373737"}},
		"link on sheet":      {Colors: map[string]string{"sheet": "#aaaaaa"}},
		"name on sheet":      {Colors: map[string]string{"name": "#696969", "sheet": "#bebebe"}},
		"name on tint":       {Colors: map[string]string{"name": "#878787"}},
		"soft text on tint":  {Colors: map[string]string{"bg": "#8c8c8c"}},
		"link on tint":       {Colors: map[string]string{"link": "#696969"}},
		"box titles":         {Colors: map[string]string{"barbg": "#787878"}},
	} {
		if !st.Unreadable() {
			t.Errorf("%s: Unreadable() = false for %v, want true", pair, st.Colors)
		}
	}
}
