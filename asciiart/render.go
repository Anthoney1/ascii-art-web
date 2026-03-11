// render.go is the drawing engine of the program.
// It is the place where plain text (like "Hello") gets turned into
// multi-row ASCII art by looking up each character in the font table
// and stitching the rows together into a finished picture.
//
// It supports three modes:
//  1. Plain      — no color at all (Render)
//  2. Colored    — one or more colors applied to substrings (RenderColored)
//  3. Justified  — words spread evenly across a fixed width (in align.go)
package asciiart

import (
	"fmt"     // Used to build error messages
	"strings" // Used to split the input into lines and to build the output efficiently
)

// colorProvider is a custom function type used as a plug-in slot in doRender.
// Any function that matches this signature can be plugged in to supply colors.
//
// The function receives:
//
//	runeIdx int    = the position (index) of the current character in the line
//	line    []rune = all the characters in the current line as a rune slice
//
// It returns a string: either an ANSI color code like "\033[31m" (red),
// or an empty string "" if this character should have no color.
//
// Using a function type here (instead of hard-coding the color logic) means
// Render can pass nil (no color needed) and RenderColored can pass its own
// logic — both reuse the same doRender engine underneath.
type colorProvider func(runeIdx int, line []rune) string

// doRender is the single shared drawing engine used by Render and RenderColored.
// All actual art-building logic lives here. The public functions above are thin
// wrappers that set things up and then call this.
//
// Parameters:
//
//	inputLines []string      = text split into lines, e.g. ["Hello", "World"]
//	cm         charMap       = the font lookup table (built by loadBanner)
//	getColor   colorProvider = function that returns a color code per character,
//	                           or nil if no coloring is needed at all
//
// Returns:
//
//	A single string containing all the art rows joined by newlines.
//	The trailing newline after the last row is removed.
func doRender(inputLines []string, cm charMap, getColor colorProvider) string {
	var sb strings.Builder // A string builder accumulates output without lots of copying
	hasContent := false    // Tracks whether we have drawn any art yet (used to handle blank lines correctly)

	for i, line := range inputLines {
		last := i == len(inputLines)-1 // Is this the very last line in the input?

		if line == "" {
			// This input line is blank (e.g. the user typed "Hello\n\nWorld").
			// A blank line in the input means: output one blank line in the art.
			// We skip the blank if it's the last line AND nothing has been drawn yet
			// to avoid printing a lone newline for inputs like "\n".
			if !last || hasContent {
				sb.WriteByte('\n') // Write a single newline to represent this blank line
			}
			continue // Move on to the next input line — nothing to draw for a blank
		}

		runes := []rune(line) // Convert the line string into a slice of runes.
		// We use runes (not bytes) so multi-byte Unicode characters count as 1 character.

		// Each character in the font is drawn as 8 horizontal rows of text.
		// We draw ALL characters on row 0 first (left to right), then row 1, etc.
		// This produces the correct side-by-side layout of the art.
		for row := 0; row < 8; row++ {
			currentColor := "" // Tracks which color is currently active on this row

			for idx, ch := range runes {
				// Look up this character's art in the font table.
				glyph, ok := cm[ch]
				if !ok {
					continue // This character is not in the font — skip it silently
				}

				// Ask the color provider what color this character should be.
				// If getColor is nil (plain render mode), wantColor stays "".
				wantColor := ""
				if getColor != nil {
					wantColor = getColor(idx, runes) // Call the injected color function
				}

				// Only write a color code when the color CHANGES.
				// Writing the same code repeatedly would waste bytes and slow rendering.
				if wantColor != currentColor {
					if currentColor != "" {
						// We were in a color — close it with the reset code first.
						// Without this, the new color would blend into the old one.
						sb.WriteString(ansiReset)
					}
					if wantColor != "" {
						// There is a new color to switch to — write its opening code.
						sb.WriteString(wantColor)
					}
					currentColor = wantColor // Update our tracker to the new color
				}

				// Write this character's art for the current row.
				// glyph[row] is one string like " _    _  " for the top of the letter H.
				sb.WriteString(glyph[row])
			}

			// Always close any open color at the very end of each row.
			// If we left a color open, it would bleed into the next row on the screen.
			if currentColor != "" {
				sb.WriteString(ansiReset)
			}

			sb.WriteByte('\n') // End of this row — move to the next line on screen
		}
		hasContent = true // We just drew something, so future blank lines should be preserved
	}

	// The loop always writes a '\n' after the last row of art.
	// We strip that trailing newline here so the output doesn't have an extra blank
	// line at the bottom when printed or inserted into the HTML page.
	out := sb.String()
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1] // Remove the last character (the trailing newline)
	}
	return out
}

// Render converts text into ASCII art with NO color applied.
// This is the simplest rendering path — just look up every character and draw it.
//
// Parameters:
//
//	input      = the text to draw, e.g. "Hello" or "Hi\nThere"
//	bannerName = which font to use: "standard", "shadow", or "thinkertoy"
//
// Returns the finished art string, or an error if the font file doesn't exist.
func Render(input, bannerName string) (string, error) {
	if input == "" {
		return "", nil // Nothing to draw — return empty immediately
	}

	cm, err := loadBanner(bannerName) // Load the font file into a lookup table
	if err != nil {
		return "", err // Font not found — return the error to the caller
	}

	// Split the input on newlines so each line is drawn separately.
	// Then pass nil for getColor — no color function = no color codes in output.
	return doRender(strings.Split(input, "\n"), cm, nil), nil
}

// RenderColored converts text into ASCII art with one or more colors applied.
//
// How colors work:
//
//	Each ColorPair says "apply this color to this substring".
//	When two pairs want to color the same character, the FIRST pair wins.
//	A pair with an empty Sub colors the ENTIRE string with that color.
//
// Parameters:
//
//	input      = the text to draw
//	bannerName = which font to use
//	pairs      = list of color instructions (built by ParseColorPairs)
//
// Returns the colored art string, or an error if the font doesn't exist
// or if no color pairs were provided.
func RenderColored(input, bannerName string, pairs []ColorPair) (string, error) {
	if input == "" {
		return "", nil // Nothing to draw — return empty immediately
	}

	if len(pairs) == 0 {
		return "", fmt.Errorf("no color pairs provided") // Must have at least one color instruction
	}

	cm, err := loadBanner(bannerName) // Load the font file
	if err != nil {
		return "", err // Font not found
	}

	// Build the color provider function by closing over the pairs slice.
	// This anonymous function will be called once per character during rendering.
	// It asks ColorAt: "which color (if any) should character at runeIdx be?"
	getColor := func(runeIdx int, line []rune) string {
		return ColorAt(runeIdx, line, pairs) // Delegate to the color matching logic in color.go
	}

	// Pass the color provider into doRender so it can color each character correctly.
	return doRender(strings.Split(input, "\n"), cm, getColor), nil
}
