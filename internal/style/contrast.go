package style

import (
	"fmt"
	"math"
	"strconv"
)

// This file answers whether a style can be read. It resolves each colour the
// way theme.css and [Style.CSS] do, and measures the text colours against the
// backgrounds theme.css paints them on.

// inkSoft is theme.css's --ink-soft, oklch(0.42 0.012 90), in sRGB.
const inkSoft = "#504d46"

// The shares of the first colour in the two color-mix(in oklab, …) values the
// check needs: theme.css's --tint (--s-bg over --s-sheet) and textSoft
// (--s-text over --s-sheet).
const (
	tintShare     = 0.55
	textSoftShare = 0.79
)

// WCAG 2's minimum contrast ratios.
const (
	needText  = 4.5 // normal text
	needLarge = 3.0 // large text and UI marks
)

// Unreadable reports whether, under any mood, some text of a page with this
// style falls below its minimum contrast.
//
// OwnMoodBox makes no difference. A "cómo estoy" box that keeps the mood
// colours has the default ones, which pass; one that takes the owner's colours
// pairs them as the rest of the page already does.
func (s Style) Unreadable() bool {
	for moodKey := range moods {
		if s.unreadableIn(moodKey) {
			return true
		}
	}
	return false
}

func (s Style) unreadableIn(moodKey string) bool {
	color := func(slot string) string {
		if c, ok := parsed(s.Colors, slot); ok {
			return c
		}
		return Default(slot, moodKey)
	}
	sheet, text := color("sheet"), color("text")
	link, name := color("link"), color("name")
	tint := mix(color("bg"), sheet, tintShare)

	// [Style.CSS] derives the soft text only when Texto or Hoja is set.
	soft := inkSoft
	_, hasText := parsed(s.Colors, "text")
	_, hasSheet := parsed(s.Colors, "sheet")
	if hasText || hasSheet {
		soft = mix(text, sheet, textSoftShare)
	}

	for _, p := range []struct {
		fg, bg string
		need   float64
	}{
		{text, sheet, needText},                    // body text, guestbook entries, the note
		{soft, sheet, needText},                    // dates, the legal line
		{link, sheet, needText},                    // links
		{name, sheet, needLarge},                   // the frame's initial, the mood label
		{name, tint, needLarge},                    // the name and the frame on the identity band
		{soft, tint, needText},                     // the address
		{link, tint, needText},                     // "Firmá el libro"
		{color("barfg"), color("barbg"), needText}, // box titles
	} {
		if contrast(p.fg, p.bg) < p.need {
			return true
		}
	}
	return false
}

// contrast is the WCAG 2 contrast ratio of two #rrggbb colours, from 1 to 21.
func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// luminance is WCAG 2's relative luminance.
func luminance(hex string) float64 {
	c := linear(hex)
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

// linear is the linear-light sRGB of a #rrggbb colour. Every caller passes a
// constant of this package or a value from [ParseHex] or [mix].
func linear(hex string) [3]float64 {
	n, _ := strconv.ParseUint(hex[1:], 16, 32)
	var c [3]float64
	for i := range c {
		v := float64((n>>(16-8*i))&0xff) / 255
		if v <= 0.04045 {
			c[i] = v / 12.92
		} else {
			c[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return c
}

// mix is CSS's color-mix(in oklab, a <share>, b), as #rrggbb.
func mix(a, b string, share float64) string {
	x, y := toOklab(linear(a)), toOklab(linear(b))
	var m [3]float64
	for i := range m {
		m[i] = share*x[i] + (1-share)*y[i]
	}
	var out [3]uint8
	for i, v := range fromOklab(m) {
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		out[i] = uint8(math.Round(255 * min(max(v, 0), 1)))
	}
	return fmt.Sprintf("#%02x%02x%02x", out[0], out[1], out[2])
}

// toOklab and fromOklab convert between linear sRGB and OKLab, with the
// matrices from https://bottosson.github.io/posts/oklab/.
func toOklab(c [3]float64) [3]float64 {
	l := math.Cbrt(0.4122214708*c[0] + 0.5363325363*c[1] + 0.0514459929*c[2])
	m := math.Cbrt(0.2119034982*c[0] + 0.6806995451*c[1] + 0.1073969566*c[2])
	s := math.Cbrt(0.0883024619*c[0] + 0.2817188376*c[1] + 0.6299787005*c[2])
	return [3]float64{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

func fromOklab(c [3]float64) [3]float64 {
	l := c[0] + 0.3963377774*c[1] + 0.2158037573*c[2]
	m := c[0] - 0.1055613458*c[1] - 0.0638541728*c[2]
	s := c[0] - 0.0894841775*c[1] - 1.2914855480*c[2]
	l, m, s = l*l*l, m*m*m, s*s*s
	return [3]float64{
		4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.6996150240*s,
	}
}
