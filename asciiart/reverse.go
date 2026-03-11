// reverse.go does the exact OPPOSITE of rendering.
// Rendering takes plain text ("Hello") and produces ASCII art (a block of characters).
// Reversing takes that ASCII art block and works backwards to recover "Hello".
//
// Think of it like a decoder ring: if you know the font that was used to draw the art,
// you can look at each column of characters and figure out which letter it represents.
//
// The process works like this:
//  1. Read the art file from disk.
//  2. Split it into groups of 8 rows (one group = one original line of text).
//  3. For each group, scan left to right and try to match the art columns
//     against every character in the font until we find a match.
//  4. Collect the matched characters to reconstruct the original text.
package asciiart

import (
	"fmt"     // For building error messages
	"os"      // For reading the art file from disk
	"strings" // For string manipulation: splitting, trimming, repeating
)

// Reverse reads an ASCII art file from disk and decodes it back to plain text.
// It needs to know which font was originally used to draw the art,
// because different fonts produce different shapes for the same letter.
//
// Parameters:
//
//	filename   = path to the file containing the ASCII art to decode
//	bannerName = the font that was used when the art was originally created
//	             ("standard", "shadow", or "thinkertoy")
//
// Returns:
//
//	(text, nil)   → the decoded original text on success
//	("",  error)  → an error if the file can't be read, font is unknown, or art is corrupted
func Reverse(filename, bannerName string) (string, error) {

	// Read the entire file from disk into a byte slice, then convert to string.
	data, err := os.ReadFile(filename)
	if err != nil {
		// File couldn't be read. The file might not exist, or we might not have read permission.
		return "", fmt.Errorf("could not read '%s': %w", filename, err)
	}

	cm, err := loadBanner(bannerName) // Load the font so we can compare art shapes against it
	if err != nil {
		return "", err // Font name is unknown — abort
	}

	// Normalise line endings: replace Windows-style "\r\n" with Unix-style "\n".
	// This ensures the code works on files created on any operating system.
	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	// When art was saved, a "\n" was appended at the very end.
	// Trim any trailing newlines now so we don't end up with a phantom empty line
	// at the bottom that would confuse the grouping logic.
	content = strings.TrimRight(content, "\n")

	if content == "" {
		return "", nil // File was empty — return empty string, no error
	}

	lines := strings.Split(content, "\n") // Cut the file into individual art rows

	// Organise the flat list of rows into logical groups.
	// Each group of 8 rows represents one original line of text.
	// A blank row between groups represents a newline in the original input.
	groups := groupLines(lines)

	var sb strings.Builder // String builder to accumulate the decoded characters

	for i, group := range groups {
		if i > 0 {
			sb.WriteByte('\n') // Put a newline between each decoded line of text
		}

		if len(group) == 0 {
			// An empty group means there was a blank line in the art file.
			// That blank line represents a newline character in the original input.
			// The '\n' we wrote above already covers this, so nothing extra to add.
			continue
		}

		// Decode this 8-row art block back into a string of characters.
		text, err := decodeRows(group, cm)
		if err != nil {
			return "", err // A character couldn't be matched — the art might be corrupted
		}

		sb.WriteString(text) // Add the decoded text for this line to our result
	}

	return sb.String(), nil
}

// groupLines organises a flat list of art rows into logical groups,
// where each group represents one original line of text.
//
// THE RULE:
//   - 8 consecutive non-blank rows → one group (represents one text line)
//   - A blank row → an empty group (represents a newline / blank line in the original input)
//
// Example — original text was "hi\nho", so the art file has:
//
//	row 0–7:  art for "hi"
//	row 8:    blank line   ← separator
//	row 9–16: art for "ho"
//
// groupLines returns: [ ["hi rows 0-7"], [], ["ho rows 0-7"] ]
//
//	group[0] = art rows for "hi"
//	group[1] = empty (represents the \n between "hi" and "ho")
//	group[2] = art rows for "ho"
func groupLines(lines []string) [][]string {
	var groups [][]string // The result: a slice of slices
	i := 0                // Current position in the lines array

	for i < len(lines) {
		if lines[i] == "" {
			// Blank line found — this represents a newline in the original text.
			groups = append(groups, []string{}) // Add an empty group as a placeholder
			i++                                 // Move past the blank line
			continue
		}

		// Collect the next block of up to 8 consecutive non-blank lines.
		var group []string
		for len(group) < 8 && i < len(lines) && lines[i] != "" {
			group = append(group, lines[i]) // Add this row to the current group
			i++                             // Move to the next line
		}

		if len(group) > 0 {
			groups = append(groups, group) // Save the completed art block as a group
		}
	}

	return groups
}

// decodeRows takes a block of up to 8 art rows and figures out what characters
// they spell out by matching the art against every character in the font.
//
// It scans from LEFT to RIGHT, matching one character-width at a time.
// For each position, it tries every character in the font and picks the one
// whose art matches exactly.
//
// Parameters:
//
//	rows = up to 8 strings, each being one row of the ASCII art block
//	cm   = the font lookup table to match against
//
// Returns:
//
//	the decoded string (e.g. "Hello") and nil on success
//	("", error) if a character could not be matched
func decodeRows(rows []string, cm charMap) (string, error) {

	// Ensure we always have exactly 8 rows to work with.
	// If the input block has fewer (e.g. truncated file), pad with empty strings.
	// Empty strings act like blank rows and still allow matching in most fonts.
	padded := make([]string, 8)
	for i := 0; i < 8; i++ {
		if i < len(rows) {
			padded[i] = rows[i] // Copy the real row
		}
		// Rows beyond len(rows) stay as "" — Go zero-initialises string slices
	}

	// Find the longest row so we know how far right we need to scan.
	maxLen := 0
	for _, row := range padded {
		if len(row) > maxLen {
			maxLen = len(row)
		}
	}

	if maxLen == 0 {
		return "", nil // All rows are empty — nothing to decode
	}

	// Pad all rows to the same length by appending spaces.
	// This lets us safely slice any row from position pos to pos+width
	// without worrying about going out of bounds.
	for i := range padded {
		if len(padded[i]) < maxLen {
			padded[i] += strings.Repeat(" ", maxLen-len(padded[i])) // Right-pad with spaces
		}
	}

	var result strings.Builder // Accumulates the decoded characters
	pos := 0                   // Current horizontal position as we scan left to right

	// Scan across the full width of the art block.
	for pos < maxLen {
		// Try to identify which character's art appears at column 'pos'.
		ch, width, err := matchGlyph(pos, padded, cm)
		if err != nil {
			// No character in the font matched the art at this position.
			// The file is probably corrupted or was made with a different font.
			return "", err
		}

		result.WriteRune(ch) // Record the successfully decoded character
		pos += width         // Jump forward by the width of the character we just matched
	}

	return result.String(), nil
}

// matchGlyph checks which character from the font appears at column 'pos'
// in the art block. It tries every printable character in ASCII order
// (space first, then !, ", ..., all the way to ~) and returns the first match.
//
// WHY ASCII ORDER?
// Checking in a consistent order means the result is deterministic —
// even if two characters happened to have identical art (very unlikely),
// we always pick the same one.
//
// Parameters:
//
//	pos  = the column position to start matching at
//	rows = the 8 rows of art (all padded to the same length)
//	cm   = the font lookup table
//
// Returns:
//
//	(rune, width, nil)   → the matched character and how many columns wide it is
//	(0,    0,     error) → if no character matched at this position
func matchGlyph(pos int, rows []string, cm charMap) (rune, int, error) {

	for code := 32; code <= 126; code++ { // Try every printable ASCII character in order
		ch := rune(code)    // Convert the code number to the actual character (e.g. 65 → 'A')
		glyph, ok := cm[ch] // Look up this character's art in the font table
		if !ok {
			continue // This character isn't in the font — skip it
		}

		width := len(glyph[0]) // All 8 rows of a character have the same width; row 0 is sufficient

		if pos+width > len(rows[0]) {
			continue // This character's art would go past the end of the line — can't match here
		}

		// Check whether this character's art matches the art in ALL 8 rows
		// starting at column 'pos'. ALL 8 rows must match — one mismatch means wrong character.
		match := true
		for row := 0; row < 8; row++ {
			if rows[row][pos:pos+width] != glyph[row] {
				// This row doesn't match — this is the wrong character
				match = false
				break // No need to check the remaining rows
			}
		}

		if match {
			return ch, width, nil // Found it! Return the character and its width.
		}
	}

	// We checked every character and nothing matched.
	// The art at this position doesn't correspond to any known character.
	return 0, 0, fmt.Errorf("could not decode character at position %d", pos)
}
