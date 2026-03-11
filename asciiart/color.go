// color.go is responsible for everything related to color in this program.
// It does three things:
//  1. Stores the mapping from color names (like "red") to ANSI terminal codes.
//  2. Parses the user's --color= flag string into a usable list of color instructions.
//  3. Decides, for any given character position in a line, what color (if any) to apply.
package asciiart

import "strings" // Used to split the color flag string and to do case-insensitive lookup

// ansiReset is the universal "stop coloring" command for terminals.
// After writing this code, the terminal goes back to its default color.
// "\033" is the Escape character (ASCII 27). "[0m" is the reset instruction.
const ansiReset = "\033[0m"

// ColorPair bundles one color instruction together.
// It answers the question: "which color should be applied to which part of the text?"
//
// Color = the name of the color to use, e.g. "red", "blue", "bright-green"
// Sub   = the piece of text to color. If Sub is empty, the ENTIRE string gets colored.
//
// Example usages:
//
//	ColorPair{Color: "red",  Sub: "ell"}   → color every occurrence of "ell" red
//	ColorPair{Color: "blue", Sub: ""}      → color the whole string blue
type ColorPair struct {
	Color string // Color name as the user typed it (e.g. "red", "bright-blue")
	Sub   string // Substring to target. Empty string means "color everything".
}

// ansiColors is the master lookup table that maps friendly color names to the
// secret codes that terminals use to switch text color.
//
// How ANSI codes work:
//
//	"\033["  = start of an ANSI escape sequence (ESC + "[")
//	The number(s) in the middle tell the terminal what to do
//	"m"      = end of the sequence (the letter "m" marks the end)
//
// Standard colors use codes 30–37 (normal) and 90–97 (bright variants).
// Special colors (orange, pink, purple) use the 256-color format: "38;5;<number>".
var ansiColors = map[string]string{
	"black":          "\033[30m",       // Standard dark black
	"red":            "\033[31m",       // Standard red
	"green":          "\033[32m",       // Standard green
	"yellow":         "\033[33m",       // Standard yellow
	"blue":           "\033[34m",       // Standard blue
	"magenta":        "\033[35m",       // Standard magenta (purple-pink)
	"cyan":           "\033[36m",       // Standard cyan (blue-green)
	"white":          "\033[37m",       // Standard light gray / white
	"gray":           "\033[90m",       // Bright black = dark gray
	"bright-red":     "\033[91m",       // Vivid red
	"bright-green":   "\033[92m",       // Vivid green
	"bright-yellow":  "\033[93m",       // Vivid yellow
	"bright-blue":    "\033[94m",       // Vivid blue
	"bright-magenta": "\033[95m",       // Vivid magenta
	"bright-cyan":    "\033[96m",       // Vivid cyan
	"bright-white":   "\033[97m",       // Pure white
	"orange":         "\033[38;5;208m", // 256-color palette entry 208 ≈ orange
	"pink":           "\033[38;5;213m", // 256-color palette entry 213 ≈ pink
	"purple":         "\033[38;5;129m", // 256-color palette entry 129 ≈ purple
}

// ansiCode looks up a color name and returns its terminal escape code.
//
// Returns:
//
//	(code string, true)  → if the color name is recognised
//	("",           false) → if the color name is unknown
//
// The lookup is case-insensitive so "Red", "RED", and "red" all find the same entry.
func ansiCode(name string) (string, bool) {
	code, ok := ansiColors[strings.ToLower(name)] // Normalise to lowercase before lookup
	return code, ok
}

// ParseColorPairs reads the raw value of the --color= flag and converts it into
// a slice of ColorPair structs that the renderer can use directly.
//
// SUPPORTED FORMATS:
//
//	"red"                  → one pair, color=red,  sub="" (color everything red)
//	"red:Hello"            → one pair, color=red,  sub="Hello"
//	"red:Hel,blue:lo"      → two pairs: "Hel" in red, "lo" in blue
//	"red:Hello,green"      → two pairs: "Hello" in red, everything else could be green
//
// SPLITTING RULES:
//   - Pairs are separated by commas.
//   - Within each pair, the first colon separates the color from the substring.
//   - If there is no colon, the whole segment is treated as a color name (Sub = "").
//   - Extra whitespace around segments is trimmed.
//
// Returns (pairs, "") on success.
// Returns (nil, errorMessage) if any color name is not in our list.
func ParseColorPairs(raw string) ([]ColorPair, string) {

	segments := strings.Split(raw, ",") // Split "red:ell,blue:wor" → ["red:ell", "blue:wor"]

	pairs := make([]ColorPair, 0, len(segments)) // Allocate a slice to hold the results

	for _, seg := range segments {
		seg = strings.TrimSpace(seg) // Remove accidental spaces around the segment

		if seg == "" {
			continue // Skip empty entries (e.g. a trailing comma produces an empty segment)
		}

		var pair ColorPair // A single color instruction we are building right now

		if idx := strings.Index(seg, ":"); idx != -1 {
			// A colon was found — split on the FIRST colon only.
			// Using Index + slicing (rather than Split) means a colon IN the substring still works.
			pair.Color = seg[:idx] // Everything before the first colon is the color name
			pair.Sub = seg[idx+1:] // Everything after the first colon is the target substring
		} else {
			// No colon in this segment — the whole thing is just a color name.
			// An empty Sub means "apply this color to the entire string".
			pair.Color = seg
			pair.Sub = ""
		}

		// Validate that we actually know this color name before accepting the pair.
		// This gives the user a clear error instead of silently producing no color.
		if _, ok := ansiCode(pair.Color); !ok {
			return nil, "unknown color '" + pair.Color + "'" // Abort with an error message
		}

		pairs = append(pairs, pair) // This pair is valid — add it to the list
	}

	// If nothing was parsed at all (e.g. the flag was just whitespace or commas), report it.
	if len(pairs) == 0 {
		return nil, "no valid color pairs found"
	}

	return pairs, "" // Empty error string signals success
}

// ColorAt decides what ANSI color code (if any) the character at position runeIdx
// should be painted with, given a list of ColorPairs to check.
//
// It checks the pairs IN ORDER and returns the code of the FIRST one that matches.
// This is the "first match wins" rule: if two pairs both want to color the same
// character, the pair that appears FIRST in the list takes priority.
//
// Returns the ANSI color code string (e.g. "\033[31m") if a pair matches,
// or an empty string "" if no pair applies to this character position.
func ColorAt(runeIdx int, line []rune, pairs []ColorPair) string {
	for _, pair := range pairs {
		// Check if this character position falls inside the pair's target substring
		if isColored(runeIdx, line, pair.Sub) {
			code, _ := ansiCode(pair.Color) // We already validated this in ParseColorPairs
			return code                     // Return the matching color code immediately
		}
		// If this pair doesn't match, fall through and try the next one
	}
	return "" // None of the pairs matched this position — no color needed
}

// isColored checks whether character position runeIdx sits inside any occurrence
// of the substring within the line of runes.
//
// Special case: if substring is empty (""), every position is considered colored.
// This implements the "no substring = color everything" behaviour.
//
// HOW THE SEARCH WORKS:
// Instead of scanning the whole line for every position (slow), we only check
// the starting positions that could possibly cover runeIdx.
// A match of length L starting at position S covers positions S through S+L-1.
// So runeIdx is covered if a match starts anywhere in the window:
//
//	(runeIdx - subLen + 1)  to  runeIdx
//
// Example: line = ['k','i','t','t','e','n'], substring = "kit" (length 3)
//
//	runeIdx=0 → check starts 0-2 to 0 → checks start=0 → matches → true
//	runeIdx=1 → check starts -1 to 1  → checks start=0 (skips -1) → matches → true
//	runeIdx=2 → check starts 0  to 2  → checks start=0 → matches → true
//	runeIdx=3 → check starts 1  to 3  → none of these start positions match "kit" → false
func isColored(runeIdx int, line []rune, substring string) bool {
	if substring == "" {
		return true // Empty substring means: color every character
	}

	subRunes := []rune(substring) // Convert the substring string into individual runes for comparison
	subLen := len(subRunes)       // How many characters long the substring is
	lineLen := len(line)          // How many characters long the full line is

	// Check every starting position that could cover runeIdx.
	for start := runeIdx - subLen + 1; start <= runeIdx; start++ {
		if start < 0 || start+subLen > lineLen {
			continue // This starting position goes out of bounds — skip it
		}

		// Try to match the substring character by character starting at 'start'
		match := true
		for j := 0; j < subLen; j++ {
			if line[start+j] != subRunes[j] {
				match = false // Characters don't match — this start position is not a match
				break         // No need to check the remaining characters
			}
		}

		if match {
			return true // Found a match that covers runeIdx — this position should be colored
		}
	}

	return false // No matching occurrence covers runeIdx — this position stays uncolored
}
