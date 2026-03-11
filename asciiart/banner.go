// banner.go is responsible for loading font files and building the lookup table
// the rest of the program uses to find the ASCII art for any given character.
//
// The three supported fonts are: standard, shadow, and thinkertoy.
// Each font is stored in a .txt file in the banners/ folder.
// Thanks to Go's embed feature, these files are baked INTO the compiled binary,
// so the program works as a single file with no separate font files needed at runtime.
package asciiart

import (
	"embed"   // Allows us to embed files into the compiled binary at build time
	"fmt"     // Used to format error messages
	"strings" // Used to split and normalise the file content
)

// The special //go:embed comment below is a compile-time instruction to Go:
// "Before building the binary, find all .txt files inside the banners/ folder
// and pack their contents into the variable bannerFiles."
//
// After this, bannerFiles behaves like a mini read-only filesystem in memory.
// We can call bannerFiles.ReadFile("banners/standard.txt") and get the file contents
// without ever touching the real disk at runtime.
//
//go:embed banners/*.txt
var bannerFiles embed.FS // embed.FS is a read-only in-memory filesystem

// charMap is the lookup table (also called a dictionary or map) that the renderer uses.
//
// Key   = a single character like 'A', 'b', '3', or '!'
// Value = a slice of exactly 8 strings — one string for each row of that character's art
//
// Example: the letter 'H' in the standard font might be stored as:
//
//	'H' → [
//	  " _    _  ",   ← row 0 (top of the H)
//	  "| |  | | ",   ← row 1
//	  "| |__| | ",   ← row 2
//	  "|  __  | ",   ← row 3 (the crossbar)
//	  "| |  | | ",   ← row 4
//	  "|_|  |_| ",   ← row 5
//	  "          ",  ← row 6 (blank descender)
//	  "          ",  ← row 7 (blank descender)
//	]
//
// The type alias "rune" means Unicode code point — it handles all printable characters.
type charMap map[rune][]string

// loadBanner reads a font file by name, parses its structured content,
// and returns a charMap that the renderer can use for instant character lookups.
//
// Parameters:
//
//	name = font name without path or extension, e.g. "standard", "shadow", "thinkertoy"
//
// Returns:
//
//	(charMap, nil)  on success — the lookup table is ready to use
//	(nil, error)    on failure — e.g. the font name doesn't exist
func loadBanner(name string) (charMap, error) {

	// Try to read the font file from the embedded filesystem.
	// The path must match the pattern in the //go:embed directive exactly.
	data, err := bannerFiles.ReadFile("banners/" + name + ".txt")
	if err != nil {
		// The file was not found in the embedded FS.
		// This happens when the user provides an unknown font name.
		return nil, fmt.Errorf("banner '%s' not found", name)
	}

	// Font files may have been created on Windows, which uses "\r\n" (CRLF) for newlines.
	// Mac and Linux use "\n" (LF) only. We normalise to "\n" so the rest of the
	// code always deals with one consistent newline style.
	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	// Split the entire file into a flat list of individual lines.
	// For example, "row1\nrow2\nrow3" becomes ["row1", "row2", "row3"].
	lines := strings.Split(content, "\n")

	cm := make(charMap) // Start with an empty lookup table — we'll fill it in below

	// HOW A FONT FILE IS STRUCTURED:
	//
	// Each font file contains art for every printable ASCII character,
	// from space (ASCII code 32) to tilde ~ (ASCII code 126).
	// They appear in the same order as the standard ASCII table.
	//
	// Each character's art block takes up exactly 9 lines:
	//   Lines 1–8 = the 8 rows of art for that character
	//   Line 9    = a blank separator line before the next character
	//
	// The entire file also starts with one blank line before the very first character.
	//
	// So the file layout looks like this:
	//   [blank line]        ← skip this
	//   [8 rows for SPACE]  ← art for ASCII 32 (space)
	//   [blank line]        ← separator
	//   [8 rows for !]      ← art for ASCII 33
	//   [blank line]        ← separator
	//   [8 rows for "]      ← art for ASCII 34
	//   ... and so on up to ~

	idx := 0 // idx is our current read position as we scan through the lines array

	// Skip the blank line at the very beginning of the file.
	if idx < len(lines) && lines[idx] == "" {
		idx++ // Move past the opening blank line
	}

	// Read the art for every printable character in ASCII order.
	// code 32 = space, code 33 = !, code 34 = ", ..., code 126 = ~
	for code := 32; code <= 126; code++ {

		block := make([]string, 8) // Allocate space for the 8 art rows of this character

		// Read the next 8 lines from the file — these are the 8 rows of art.
		for i := 0; i < 8; i++ {
			if idx < len(lines) {
				block[i] = lines[idx] // Store this row in our block
				idx++                 // Advance to the next line in the file
			}
			// If we run out of lines early (malformed file), the remaining rows
			// stay as "" (empty string), which renders as blank space.
		}

		// Store the completed 8-row block in the lookup table.
		// rune(code) converts the integer (e.g. 65) to the character it represents ('A').
		cm[rune(code)] = block

		// Consume the blank separator line between characters.
		// We check it IS blank before skipping, just to be safe with edge cases.
		if idx < len(lines) && lines[idx] == "" {
			idx++ // Skip the separator blank line
		}
	}

	return cm, nil // Return the completed lookup table with no error
}
