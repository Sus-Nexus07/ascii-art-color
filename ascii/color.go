package ascii

import(
	"strings"
	"fmt"
)

// colorMap maps color names to their ANSI escape codes.
// Basic colors (30-37) use the standard 8-color ANSI palette.
// Extended colors use the 256-color palette format: \033[38;5;<n>m
var colorMap = map[string]string{
		// Standard 8 ANSI colors
    "black":   "\033[30m",
    "red":     "\033[31m",
    "green":   "\033[32m",
    "yellow":  "\033[33m",
    "blue":    "\033[34m",
    "magenta": "\033[35m",
    "cyan":    "\033[36m",
    "white":   "\033[37m",

	// Extended 256-color palette colors
	"orange":  "\033[38;5;208m",
	"pink":    "\033[38;5;213m",
	"purple":  "\033[38;5;135m",
	"gold":    "\033[38;5;220m",
	"silver":  "\033[38;5;250m",
	"brown":   "\033[38;5;130m",
	"lime":    "\033[38;5;118m",
	"navy":    "\033[38;5;18m",
	"teal":    "\033[38;5;30m",
	"maroon":  "\033[38;5;88m",
}
// ResetCode is the ANSI escape code that resets the terminal color back to default.
// It is written after every colored character to prevent color bleeding.
const ResetCode = "\033[0m"

// GetColor resolves a color input to an ANSI escape code string.
// It supports three notations:
//   - Named colors: "red", "blue", "gold" etc. (looked up in colorMap)
//   - RGB notation: "rgb(255,0,0)" (converted to 24-bit ANSI code)
//
// Returns an empty string if the color is not recognized.
func GetColor(color string) string {
		// Check if the user passed an RGB value e.g. rgb(255,0,0)
    if strings.HasPrefix(strings.ToLower(color), "rgb(") {
        var r, g, b int
		// Parse the three integer values from the rgb(...) string
        fmt.Sscanf(color, "rgb(%d,%d,%d)", &r, &g, &b)
		// Convert to a 24-bit ANSI true color escape code
        return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
    }

	// Fall back to named color lookup in the colorMap
	// strings.ToLower makes the lookup case-insensitive
    c, ok := colorMap[strings.ToLower(color)]
    if !ok {
		// Color not found — return empty string to signal invalid color
        return ""
    }
    return c
}
