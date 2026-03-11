// align.go handles two things:
//  1. Detecting how wide the user's terminal window is.
//  2. Positioning ASCII art within that width (left, right, center, or justify).
//
// Alignment is about adding spaces so the art block lands in the right place:
//
//	left    → no change (art starts at column 0)
//	right   → pad the LEFT side so the art ends at the right edge
//	center  → pad the LEFT side equally on all rows so the block sits in the middle
//	justify → stretch gaps BETWEEN words so the full line fills the terminal width
package asciiart

import (
	"strings" // For strings.Repeat (adding padding spaces) and strings.Split / Fields
	"syscall" // For making a low-level OS system call to ask the terminal its size
	"unsafe"  // Required to pass a Go struct's memory address into the OS system call
)

// winsize is a small struct (container) that matches the layout the operating system
// uses when it reports the terminal window size.
// We pass a pointer to this struct to the OS, and the OS fills in the fields.
// We only care about Col (the number of columns = the width in characters).
type winsize struct {
	Row    uint16 // Number of rows (lines) tall the terminal is — we don't use this
	Col    uint16 // Number of columns wide the terminal is — THIS is what we need
	Xpixel uint16 // Terminal width in pixels — we don't use this
	Ypixel uint16 // Terminal height in pixels — we don't use this
}

// TerminalWidth asks the operating system how wide the current terminal window is.
// For example, a typical terminal might be 80, 120, or 200 characters wide.
//
// If we can't get the width (e.g. the program is running without a terminal, or in a
// test environment), we fall back to 80 — the historic safe default.
func TerminalWidth() int {
	ws := &winsize{} // Create an empty winsize struct for the OS to fill in

	// syscall.Syscall sends a direct request to the operating system kernel.
	// SYS_IOCTL is a general-purpose "input/output control" system call.
	// TIOCGWINSZ is the specific sub-command meaning "get terminal window size".
	// We give it a pointer to our empty winsize struct; the OS writes the answer there.
	ret, _, _ := syscall.Syscall(
		syscall.SYS_IOCTL,           // Type of system call: I/O control
		uintptr(1),                  // File descriptor 1 = standard output (the terminal we print to)
		uintptr(syscall.TIOCGWINSZ), // Sub-command: get window size
		uintptr(unsafe.Pointer(ws)), // Where to write the result (our winsize struct)
	)

	if ret != 0 || ws.Col == 0 {
		// ret != 0 means the system call failed.
		// ws.Col == 0 means it succeeded but reported 0 columns (shouldn't happen, but defensive).
		// In either case, fall back to 80 columns.
		return 80
	}

	return int(ws.Col) // Convert uint16 to int and return the actual terminal width
}

// displayWidth counts how many VISIBLE characters are in a string.
// It intentionally ignores ANSI color codes because those codes are invisible
// — they tell the terminal to change color but don't take up any space on screen.
//
// WHY THIS MATTERS:
// When a line contains color codes like "\033[31m" (red on) and "\033[0m" (reset),
// len(line) counts those invisible bytes too. If we used len() for padding math,
// we'd add too few spaces and the alignment would be wrong.
// displayWidth counts only the characters the user actually SEES.
//
// Example:
//
//	Input:  "\033[31mhello\033[0m"
//	len():  16 bytes  ← counts the invisible codes
//	displayWidth(): 5 ← counts only "hello"
func displayWidth(s string) int {
	inEscape := false // Flag: are we currently inside an invisible escape code?
	width := 0        // Running count of visible characters only

	for _, ch := range s {
		if ch == '\033' {
			// '\033' is the Escape character — it always starts an ANSI color code.
			// Flip the flag so we stop counting until the code ends.
			inEscape = true
			continue // Don't count the escape character itself
		}
		if inEscape {
			if ch == 'm' {
				// 'm' is always the last character of an ANSI color code (e.g. "\033[31m").
				// The code is over — start counting visible characters again.
				inEscape = false
			}
			continue // Don't count characters that are inside the escape code
		}
		width++ // This is a real visible character — count it
	}
	return width
}

// IsValidAlign checks whether the given alignment name is one we support.
// Used by the HTTP handler to validate what the user submitted in the form.
// Returns true for "left", "right", "center", "justify"; false for anything else.
func IsValidAlign(align string) bool {
	switch align {
	case "left", "right", "center", "justify":
		return true // Known alignment — we can handle this
	}
	return false // Unknown alignment — reject it
}

// AlignLines adds padding spaces to each line of ASCII art so the whole block
// lands in the correct horizontal position within the terminal.
//
// Parameters:
//
//	lines     = the art split into individual rows (one string per row)
//	align     = "left", "right", or "center" ("justify" is handled by RenderJustified)
//	termWidth = how many columns wide the terminal (or the web output area) is
//
// How each alignment works:
//
//	left   → return the lines unchanged (no padding needed)
//	right  → add N spaces on the left of each row so it ends at the right edge
//	center → add the same padding to EVERY row, based on the WIDEST row,
//	          so the whole block appears centered (not each row individually)
func AlignLines(lines []string, align string, termWidth int) []string {
	if align == "left" || align == "" {
		return lines // Left alignment means no change — return as-is
	}

	// Find the widest line in the art block.
	// We use displayWidth (not len) to avoid counting invisible color codes.
	// Center alignment needs this to calculate a uniform padding for all rows.
	maxWidth := 0
	for _, line := range lines {
		if w := displayWidth(line); w > maxWidth {
			maxWidth = w // Update maximum if this line is wider
		}
	}

	result := make([]string, len(lines)) // Allocate output slice — same length as input

	for i, line := range lines {
		w := displayWidth(line) // Visible width of THIS specific row

		switch align {
		case "right":
			// Right-align: add spaces on the left so the line ends at the terminal's right edge.
			// Example: terminal is 80 wide, line is 10 visible chars → add 70 spaces on the left.
			pad := termWidth - w
			if pad < 0 {
				pad = 0 // Safety: never add a negative number of spaces (art wider than terminal)
			}
			result[i] = strings.Repeat(" ", pad) + line // Prepend the spaces

		case "center":
			// Center-align: all rows get the SAME amount of left padding.
			// The padding is calculated from the WIDEST row, not each row's own width.
			// This makes the entire art BLOCK appear centered, not each row on its own.
			// Example: widest row is 50 chars, terminal is 80 → pad = (80-50)/2 = 15 spaces.
			pad := (termWidth - maxWidth) / 2
			if pad < 0 {
				pad = 0 // Safety: art wider than terminal
			}
			result[i] = strings.Repeat(" ", pad) + line // Prepend the spaces

		default:
			result[i] = line // Unknown alignment — leave this row unchanged
		}
	}
	return result
}

// RenderJustified renders ASCII art in "justify" mode — like a newspaper column
// where both the left AND right edges of each line are perfectly aligned.
// It achieves this by spreading extra spaces evenly into the gaps BETWEEN words.
//
// HOW IT WORKS (step by step):
//  1. Render each word separately so we know exactly how wide each one is.
//  2. Calculate how much empty space is left over after all words are placed.
//  3. Divide that leftover space into equal gaps between words.
//  4. Any remainder pixels are distributed one-per-gap to the leftmost gaps.
//  5. Draw all 8 rows of art with those calculated gaps between word blocks.
//
// Edge cases:
//   - A line with only ONE word cannot be justified (no gaps to widen), so it's left-aligned.
//   - An empty input line produces a blank line in the output.
//
// Parameters:
//
//	input      = the text to render (may include \n for multiple lines)
//	bannerName = which font to use
//	termWidth  = the total width in characters to fill
func RenderJustified(input, bannerName string, termWidth int) (string, error) {
	if input == "" {
		return "", nil // Nothing to draw — return empty immediately
	}

	cm, err := loadBanner(bannerName) // Load the font lookup table
	if err != nil {
		return "", err // Font not found — abort
	}

	inputLines := strings.Split(input, "\n") // Split the full input into individual text lines
	var sb strings.Builder                   // String builder for the final output
	hasContent := false                      // Tracks whether we have written any art yet

	for i, line := range inputLines {
		last := i == len(inputLines)-1 // Is this the last line?

		if line == "" {
			// Blank input line = output a blank line (represents a newline in the art)
			if !last || hasContent {
				sb.WriteByte('\n')
			}
			continue // Nothing to justify on a blank line
		}

		words := strings.Fields(line) // Split the line into words, ignoring extra spaces
		if len(words) == 0 {
			continue // Nothing to draw
		}

		// wordArt stores the rendered ASCII art for a single word.
		type wordArt struct {
			rows  []string // The 8 art rows for this word
			width int      // The visual width of the widest row (used for gap math)
		}

		arts := make([]wordArt, len(words)) // One slot per word in this line
		totalArtWidth := 0                  // Sum of all words' widths (before gaps)

		for j, word := range words {
			// Render this word in isolation (no color, since justify+color isn't supported).
			// doRender returns all 8 rows as one string separated by newlines.
			rendered := doRender([]string{word}, cm, nil)

			rows := strings.Split(rendered, "\n") // Split the result into its 8 individual rows

			// Ensure we always have exactly 8 rows (pad with empty strings if needed).
			for len(rows) < 8 {
				rows = append(rows, "") // Add an empty row to reach 8
			}

			// Find the widest row for this word — that's the effective width of the word block.
			maxW := 0
			for _, r := range rows {
				if len(r) > maxW {
					maxW = len(r)
				}
			}

			arts[j] = wordArt{rows: rows, width: maxW} // Store the art and its width
			totalArtWidth += maxW                      // Add to the running total width
		}

		numGaps := len(words) - 1                  // Number of gaps = words minus 1
		totalGapSpace := termWidth - totalArtWidth // Total space available for all gaps combined

		if totalGapSpace < 0 {
			totalGapSpace = 0 // Art is already wider than the terminal — no room for gaps
		}

		spacePerGap := 0 // Base gap width that every gap gets
		extraSpaces := 0 // Extra spaces to distribute when the division has a remainder

		if numGaps > 0 {
			spacePerGap = totalGapSpace / numGaps // Integer division: base gap for every gap
			extraSpaces = totalGapSpace % numGaps // Remainder: spread one extra space across the first few gaps
		}
		// Example: 3 words, 71 spaces of room left → spacePerGap=35, extraSpaces=1
		// → gap 0 gets 36, gap 1 gets 35 → total = 36+35 = 71 ✓

		// Now draw all 8 rows of the justified line.
		for row := 0; row < 8; row++ {
			for j, art := range arts {
				// Get this word's art for the current row (empty string if row is out of range).
				artLine := ""
				if row < len(art.rows) {
					artLine = art.rows[row]
				}

				// Pad this row to the full width of the word block.
				// Without padding, shorter rows would make the gaps inconsistent
				// across different rows of the same word.
				if len(artLine) < art.width {
					artLine += strings.Repeat(" ", art.width-len(artLine))
				}

				sb.WriteString(artLine) // Write this word's art row

				// After every word except the last, insert the calculated gap.
				if j < len(arts)-1 {
					gap := spacePerGap
					if j < extraSpaces {
						gap++ // The first 'extraSpaces' gaps get one bonus space each
					}
					sb.WriteString(strings.Repeat(" ", gap)) // Write the gap spaces
				}
			}
			sb.WriteByte('\n') // Finished drawing this row across all words
		}
		hasContent = true // We drew something — future blank lines will be preserved
	}

	// Remove the trailing newline that the loop adds after the last row of art.
	out := sb.String()
	if len(out) > 0 && out[len(out)-1] == '\n' {
		out = out[:len(out)-1]
	}
	return out, nil
}
