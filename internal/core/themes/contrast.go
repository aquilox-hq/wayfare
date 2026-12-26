package themes

import (
	"math"
	"strconv"
)

// minContrast is the least that WCAG, the accessibility standard, asks of large
// text and controls. A theme below it is not a matter of taste.
const minContrast = 3

// contrast is how far apart two colours are, by WCAG: from 1, the same, to 21,
// black and white.
func contrast(a, b string) float64 {
	first, second := luminance(a), luminance(b)
	return (max(first, second) + 0.05) / (min(first, second) + 0.05)
}

// luminance is how bright a colour written as #rrggbb looks, from 0 to 1.
func luminance(color string) float64 {
	weights := []float64{0.2126, 0.7152, 0.0722} // Red, green and blue, as the eye sees them.
	total := 0.0
	for i, weight := range weights {
		value, _ := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8) // Its shape was checked.
		part := float64(value) / 255
		if part <= 0.04045 {
			part /= 12.92
		} else {
			part = math.Pow((part+0.055)/1.055, 2.4)
		}
		total += weight * part
	}
	return total
}
