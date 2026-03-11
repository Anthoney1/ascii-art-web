// asciiart_test.go contains all the automated tests for this package.
// Each test checks that one specific thing works correctly.
//
// To run all tests: go test ./asciiart/
// To run with details: go test ./asciiart/ -v
//
// How tests work in Go:
//   - Each function starting with "Test" is automatically run by the test tool.
//   - t.Fatalf() stops the test immediately and marks it as failed.
//   - t.Errorf() marks the test as failed but lets it keep running.
package asciiart

import (
	"os"      // For reading files back from disk in the output tests
	"strings" // For checking what's inside the result strings
	"testing" // The built-in Go testing library
)

// =============================================================================
// RENDER TESTS
// These tests check that plain ASCII art (no color) is drawn correctly.
// =============================================================================

// TestRenderHello checks that "Hello" produces exactly 8 lines of art
// and that the first line looks right (starts with the top of the letter H).
func TestRenderHello(t *testing.T) {
	result, err := Render("Hello", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(result, "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines, got %d", len(lines))
	}
	if !strings.HasPrefix(lines[0], " _    _") {
		t.Errorf("unexpected first line: %q", lines[0])
	}
}

// TestRenderEmptyString checks that passing an empty string returns empty output.
// The program should not crash or produce anything for an empty input.
func TestRenderEmptyString(t *testing.T) {
	result, err := Render("", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("expected empty output, got %q", result)
	}
}

// TestRenderNewlineOnly checks that a single newline character produces
// just 1 line in the output (a blank separator, nothing more).
func TestRenderNewlineOnly(t *testing.T) {
	result, err := Render("\n", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 1 {
		t.Errorf("expected 1 line, got %d", len(strings.Split(result, "\n")))
	}
}

// TestRenderTrailingNewline checks that "Hello\n" (with a newline at the end)
// produces 9 lines: 8 for "Hello" plus 1 extra blank line from the trailing newline.
func TestRenderTrailingNewline(t *testing.T) {
	result, err := Render("Hello\n", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 9 {
		t.Errorf("expected 9 lines, got %d", len(strings.Split(result, "\n")))
	}
}

// TestRenderSpace checks that a single space character still produces 8 rows.
// Space has an art drawing just like any other character -- it is just blank.
func TestRenderSpace(t *testing.T) {
	result, err := Render(" ", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 8 {
		t.Errorf("expected 8 lines for space")
	}
}

// TestRenderNumbers checks that all number characters (0-9) render without errors.
func TestRenderNumbers(t *testing.T) {
	if _, err := Render("1234567890", "standard"); err != nil {
		t.Fatalf("error: %v", err)
	}
}

// TestRenderSpecialChars checks that common symbols render without errors.
func TestRenderSpecialChars(t *testing.T) {
	if _, err := Render("!@#$%^&*()", "standard"); err != nil {
		t.Fatalf("error: %v", err)
	}
}

// TestRenderMultiLine checks that "Hello\nThere" (two lines) produces 16 rows.
// Each line of text = 8 rows of art, so 2 lines = 16 rows.
func TestRenderMultiLine(t *testing.T) {
	result, err := Render("Hello\nThere", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 16 {
		t.Errorf("expected 16 lines, got %d", len(strings.Split(result, "\n")))
	}
}

// TestRenderDoubleNewline checks that "Hello\n\nThere" produces 17 rows.
// 8 (Hello) + 1 (the blank line between them) + 8 (There) = 17 rows.
func TestRenderDoubleNewline(t *testing.T) {
	result, err := Render("Hello\n\nThere", "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 17 {
		t.Errorf("expected 17 lines, got %d", len(strings.Split(result, "\n")))
	}
}

// TestRenderShadow checks that the "shadow" font works and produces 8 rows.
func TestRenderShadow(t *testing.T) {
	result, err := Render("Hello", "shadow")
	if err != nil {
		t.Fatalf("shadow error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 8 {
		t.Errorf("expected 8 lines")
	}
}

// TestRenderThinkertoy checks that the "thinkertoy" font works and produces 8 rows.
func TestRenderThinkertoy(t *testing.T) {
	result, err := Render("Hello", "thinkertoy")
	if err != nil {
		t.Fatalf("thinkertoy error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 8 {
		t.Errorf("expected 8 lines")
	}
}

// TestBannerNotFound checks that asking for a font that does not exist
// returns an error instead of crashing.
func TestBannerNotFound(t *testing.T) {
	if _, err := Render("test", "nonexistent"); err == nil {
		t.Error("expected error for missing banner, got nil")
	}
}

// =============================================================================
// COLOR TESTS
// These tests check that colors are applied correctly to ASCII art.
// RenderColored now takes a []ColorPair instead of separate color+substring args.
// =============================================================================

// TestRenderColoredFullString checks that coloring the whole string works.
// When the ColorPair has an empty Sub, every character should be colored.
// Every non-empty row should start with the red color code and end with the reset code.
func TestRenderColoredFullString(t *testing.T) {
	// ColorPair with empty Sub means: color the entire string red
	pairs := []ColorPair{{Color: "red", Sub: ""}}
	result, err := RenderColored("Hi", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "\033[31m") {
		t.Error("expected red ANSI start code in output")
	}
	if !strings.Contains(result, "\033[0m") {
		t.Error("expected reset ANSI code in output")
	}
	for _, line := range strings.Split(result, "\n") {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "\033[31m") {
			t.Errorf("row should start with color code: %q", line)
		}
		if !strings.HasSuffix(line, "\033[0m") {
			t.Errorf("row should end with reset code: %q", line)
		}
	}
}

// TestRenderColoredSubstringPresent checks that coloring a substring that
// exactly matches the full input works correctly (the whole string gets colored).
func TestRenderColoredSubstringPresent(t *testing.T) {
	pairs := []ColorPair{{Color: "red", Sub: "kit"}}
	result, err := RenderColored("kit", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "\033[31m") {
		t.Error("expected red ANSI code when substring matches")
	}
}

// TestRenderColoredSubstringPartial checks that coloring "kit" inside "kitten"
// produces both a color-on code (for the "kit" part) and a reset code (after "kit").
func TestRenderColoredSubstringPartial(t *testing.T) {
	pairs := []ColorPair{{Color: "red", Sub: "kit"}}
	result, err := RenderColored("kitten", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "\033[31m") {
		t.Error("expected red ANSI code for kit in kitten")
	}
	if !strings.Contains(result, "\033[0m") {
		t.Error("expected reset code after colored substring")
	}
}

// TestRenderColoredSubstringNotPresent checks that when the substring does not
// appear in the text, no color codes appear in the output at all.
func TestRenderColoredSubstringNotPresent(t *testing.T) {
	pairs := []ColorPair{{Color: "red", Sub: "xyz"}}
	result, err := RenderColored("Hello", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(result, "\033[") {
		t.Error("expected no ANSI codes when substring is absent")
	}
}

// TestRenderColoredUnknownColor checks that using a color name we do not
// recognise (like "ultraviolet") returns an error instead of crashing.
func TestRenderColoredUnknownColor(t *testing.T) {
	pairs := []ColorPair{{Color: "ultraviolet", Sub: ""}}
	if _, err := RenderColored("Hello", "standard", pairs); err == nil {
		t.Error("expected error for unknown color")
	}
}

// TestRenderColoredEmpty checks that passing an empty input string
// returns empty output, even when color pairs are provided.
func TestRenderColoredEmpty(t *testing.T) {
	pairs := []ColorPair{{Color: "red", Sub: ""}}
	result, err := RenderColored("", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("expected empty output, got %q", result)
	}
}

// TestRenderMultiColor checks that two color pairs are both applied correctly.
// "Hel" should be red and "lo" should be blue in the same output string.
func TestRenderMultiColor(t *testing.T) {
	pairs := []ColorPair{
		{Color: "red", Sub: "Hel"},
		{Color: "blue", Sub: "lo"},
	}
	result, err := RenderColored("Hello", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result, "\033[31m") {
		t.Error("expected red code for 'Hel'")
	}
	if !strings.Contains(result, "\033[34m") {
		t.Error("expected blue code for 'lo'")
	}
}

// TestRenderMultiColorFirstWins checks the "first match wins" rule.
// When two pairs claim the same character, the one listed first should be applied.
// Here "Hello" (red) and "ell" (blue) overlap on "ell".
// Since red is listed first, "ell" should appear in red, not blue.
func TestRenderMultiColorFirstWins(t *testing.T) {
	pairs := []ColorPair{
		{Color: "red", Sub: "Hello"}, // listed first -- should win on overlap
		{Color: "blue", Sub: "ell"},
	}
	result, err := RenderColored("Hello", "standard", pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Red should appear (Hello wins)
	if !strings.Contains(result, "\033[31m") {
		t.Error("expected red code since 'Hello' pair is listed first")
	}
	// Blue should NOT appear (ell is fully covered by the Hello match)
	if strings.Contains(result, "\033[34m") {
		t.Error("blue should not appear since red pair covers the same characters first")
	}
}

// TestParseColorPairsValid checks that a valid comma-separated color flag is
// parsed into the correct list of ColorPair structs.
func TestParseColorPairsValid(t *testing.T) {
	pairs, errMsg := ParseColorPairs("red:ell,blue:wor")
	if errMsg != "" {
		t.Fatalf("unexpected error: %s", errMsg)
	}
	if len(pairs) != 2 {
		t.Fatalf("expected 2 pairs, got %d", len(pairs))
	}
	// Check first pair
	if pairs[0].Color != "red" || pairs[0].Sub != "ell" {
		t.Errorf("first pair wrong: got color=%q sub=%q", pairs[0].Color, pairs[0].Sub)
	}
	// Check second pair
	if pairs[1].Color != "blue" || pairs[1].Sub != "wor" {
		t.Errorf("second pair wrong: got color=%q sub=%q", pairs[1].Color, pairs[1].Sub)
	}
}

// TestParseColorPairsNoSubstring checks that a segment with no colon
// (just a color name) is parsed with an empty Sub, meaning color everything.
func TestParseColorPairsNoSubstring(t *testing.T) {
	pairs, errMsg := ParseColorPairs("green")
	if errMsg != "" {
		t.Fatalf("unexpected error: %s", errMsg)
	}
	if len(pairs) != 1 {
		t.Fatalf("expected 1 pair, got %d", len(pairs))
	}
	if pairs[0].Color != "green" || pairs[0].Sub != "" {
		t.Errorf("expected color=green sub='', got color=%q sub=%q", pairs[0].Color, pairs[0].Sub)
	}
}

// TestParseColorPairsUnknownColor checks that an unrecognised color name
// causes ParseColorPairs to return an error message instead of a pair list.
func TestParseColorPairsUnknownColor(t *testing.T) {
	pairs, errMsg := ParseColorPairs("ultraviolet:Hello")
	if errMsg == "" {
		t.Error("expected an error for unknown color, got none")
	}
	if pairs != nil {
		t.Error("expected nil pairs when color is unknown")
	}
}

// =============================================================================
// INTERNAL HELPER TESTS
// These test small helper functions that other functions rely on.
// =============================================================================

// TestIsColoredEmptySubstring checks that when the substring is empty,
// every position in the line is considered "should be colored".
// Empty substring means: color the whole string.
func TestIsColoredEmptySubstring(t *testing.T) {
	line := []rune("hello")
	for i := range line {
		if !isColored(i, line, "") {
			t.Errorf("position %d should be colored with empty substring", i)
		}
	}
}

// TestIsColoredSubstring checks the position-matching logic for a specific substring.
// Positions 0, 1, 2 are inside "kit", so they should return true.
// Positions 3, 4, 5 are outside "kit", so they should return false.
func TestIsColoredSubstring(t *testing.T) {
	line := []rune("kitten")
	for _, pos := range []int{0, 1, 2} {
		if !isColored(pos, line, "kit") {
			t.Errorf("position %d should be colored", pos)
		}
	}
	for _, pos := range []int{3, 4, 5} {
		if isColored(pos, line, "kit") {
			t.Errorf("position %d should not be colored", pos)
		}
	}
}

// TestAnsiCode checks that looking up a known color returns the right code,
// and that looking up an unknown color returns false.
func TestAnsiCode(t *testing.T) {
	code, ok := ansiCode("red")
	if !ok {
		t.Fatal("expected red to be a known color")
	}
	if code != "\033[31m" {
		t.Errorf("expected \\033[31m, got %q", code)
	}
	if _, ok := ansiCode("notacolor"); ok {
		t.Error("expected unknown color to return false")
	}
}

// =============================================================================
// FILE OUTPUT TESTS
// These tests check that writing ASCII art to a file works correctly.
// =============================================================================

// TestWriteToFile checks that content is written to a file and can be read back.
func TestWriteToFile(t *testing.T) {
	tmp := t.TempDir() + "/test.txt" // t.TempDir() creates a temporary folder that is deleted after the test
	if err := WriteToFile(tmp, "hello world"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := os.ReadFile(tmp)
	if err != nil {
		t.Fatalf("could not read back file: %v", err)
	}
	if string(data) != "hello world" {
		t.Errorf("expected %q, got %q", "hello world", string(data))
	}
}

// TestWriteToFileCreatesFile checks that writing to a path that does not exist yet
// creates the file automatically.
func TestWriteToFileCreatesFile(t *testing.T) {
	tmp := t.TempDir() + "/newfile.txt"
	if err := WriteToFile(tmp, "data"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(tmp); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}

// TestWriteToFileOverwrites checks that writing to an existing file replaces
// the old content completely rather than adding to it.
func TestWriteToFileOverwrites(t *testing.T) {
	tmp := t.TempDir() + "/overwrite.txt"
	WriteToFile(tmp, "first content")
	WriteToFile(tmp, "second content")
	data, _ := os.ReadFile(tmp)
	if string(data) != "second content" {
		t.Errorf("expected overwrite, got %q", string(data))
	}
}

// TestWriteToFileBadPath checks that trying to write to a folder that does not exist
// returns an error instead of crashing.
func TestWriteToFileBadPath(t *testing.T) {
	if err := WriteToFile("/nonexistent/path/file.txt", "data"); err == nil {
		t.Error("expected error for bad file path")
	}
}

// =============================================================================
// ALIGNMENT TESTS
// These tests check that left, right, center, and justify alignment all work.
// =============================================================================

// TestIsValidAlign checks that the four supported alignment names are accepted
// and that unknown names are rejected.
func TestIsValidAlign(t *testing.T) {
	for _, valid := range []string{"left", "right", "center", "justify"} {
		if !IsValidAlign(valid) {
			t.Errorf("expected %q to be valid", valid)
		}
	}
	for _, invalid := range []string{"middle", "top", "", "LEFT"} {
		if IsValidAlign(invalid) {
			t.Errorf("expected %q to be invalid", invalid)
		}
	}
}

// TestDisplayWidth checks that displayWidth counts visible characters correctly
// and ignores invisible ANSI color codes.
func TestDisplayWidth(t *testing.T) {
	// A plain string with no color codes -- should count all 5 characters
	if w := displayWidth("hello"); w != 5 {
		t.Errorf("expected 5, got %d", w)
	}
	// A string wrapped in red color codes -- the codes are invisible, so still 5
	if w := displayWidth("\033[31mhello\033[0m"); w != 5 {
		t.Errorf("expected 5 for ANSI-wrapped hello, got %d", w)
	}
	// An empty string -- should return 0
	if w := displayWidth(""); w != 0 {
		t.Errorf("expected 0, got %d", w)
	}
}

// TestAlignLinesLeft checks that left alignment returns the lines completely unchanged.
func TestAlignLinesLeft(t *testing.T) {
	lines := []string{"hello", "world"}
	result := AlignLines(lines, "left", 80)
	for i, line := range result {
		if line != lines[i] {
			t.Errorf("left alignment should not modify lines: got %q", line)
		}
	}
}

// TestAlignLinesRight checks that right alignment adds the correct number of
// leading spaces to push each line to the right edge of the terminal.
// "hello" is 5 chars in a 20-wide terminal = 15 spaces on the left.
// "hi" is 2 chars in a 20-wide terminal = 18 spaces on the left.
func TestAlignLinesRight(t *testing.T) {
	lines := []string{"hello", "hi"}
	result := AlignLines(lines, "right", 20)
	if !strings.HasPrefix(result[0], strings.Repeat(" ", 15)) {
		t.Errorf("expected 15 leading spaces for right align, got %q", result[0])
	}
	if !strings.HasPrefix(result[1], strings.Repeat(" ", 18)) {
		t.Errorf("expected 18 leading spaces for right align, got %q", result[1])
	}
}

// TestAlignLinesCenter checks that center alignment adds the same padding to all lines.
// The padding is based on the widest line (5 chars), so:
// pad = (21 - 5) / 2 = 8 spaces for every line.
func TestAlignLinesCenter(t *testing.T) {
	lines := []string{"hello", "hi"}
	result := AlignLines(lines, "center", 21)
	for _, line := range result {
		if !strings.HasPrefix(line, strings.Repeat(" ", 8)) {
			t.Errorf("expected 8 leading spaces for center align, got %q", line)
		}
	}
}

// TestTerminalWidth checks that TerminalWidth returns a positive number.
// In a real terminal it returns the actual width.
// In a test environment it falls back to 80.
func TestTerminalWidth(t *testing.T) {
	w := TerminalWidth()
	if w <= 0 {
		t.Errorf("expected positive terminal width, got %d", w)
	}
}

// TestRenderJustifiedSingleWord checks that a single word is just left-aligned
// (you cannot justify a single word -- there are no gaps to spread).
// Result should still be 8 rows tall.
func TestRenderJustifiedSingleWord(t *testing.T) {
	result, err := RenderJustified("hello", "standard", 80)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(strings.Split(result, "\n")) != 8 {
		t.Errorf("expected 8 lines, got %d", len(strings.Split(result, "\n")))
	}
}

// TestRenderJustifiedTwoWords checks that two words spread to fill exactly 80 columns.
// Every non-empty row should be exactly 80 characters wide.
func TestRenderJustifiedTwoWords(t *testing.T) {
	result, err := RenderJustified("hi ho", "standard", 80)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(result, "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines, got %d", len(lines))
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		if len(line) != 80 {
			t.Errorf("expected row width 80, got %d: %q", len(line), line)
		}
	}
}

// TestRenderJustifiedEmpty checks that an empty string returns empty output.
func TestRenderJustifiedEmpty(t *testing.T) {
	result, err := RenderJustified("", "standard", 80)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "" {
		t.Errorf("expected empty output, got %q", result)
	}
}

// TestRenderJustifiedBannerNotFound checks that using a font that does not exist
// returns an error instead of crashing.
func TestRenderJustifiedBannerNotFound(t *testing.T) {
	if _, err := RenderJustified("hello world", "nonexistent", 80); err == nil {
		t.Error("expected error for missing banner")
	}
}

// =============================================================================
// REVERSE TESTS
// These tests check that ASCII art files can be decoded back to plain text.
// =============================================================================

// TestReverseHello renders "hello" to art, saves it to a file,
// then reverses the file and checks we get "hello" back.
func TestReverseHello(t *testing.T) {
	result, err := Render("hello", "standard")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	tmp := t.TempDir() + "/hello.txt"
	if err := WriteToFile(tmp, result+"\n"); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "standard")
	if err != nil {
		t.Fatalf("reverse error: %v", err)
	}
	if decoded != "hello" {
		t.Errorf("expected 'hello', got %q", decoded)
	}
}

// TestReverseMultiLine checks that two lines of art decode back to two lines of text.
func TestReverseMultiLine(t *testing.T) {
	result, err := Render("hi\nho", "standard")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	tmp := t.TempDir() + "/hiho.txt"
	if err := WriteToFile(tmp, result+"\n"); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "standard")
	if err != nil {
		t.Fatalf("reverse error: %v", err)
	}
	if decoded != "hi\nho" {
		t.Errorf("expected 'hi\\nho', got %q", decoded)
	}
}

// TestReverseDoubleNewline checks that a blank line between two art blocks
// decodes back to a blank line (double newline) in the original text.
func TestReverseDoubleNewline(t *testing.T) {
	result, err := Render("hi\n\nho", "standard")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	tmp := t.TempDir() + "/hiho2.txt"
	if err := WriteToFile(tmp, result+"\n"); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "standard")
	if err != nil {
		t.Fatalf("reverse error: %v", err)
	}
	if decoded != "hi\n\nho" {
		t.Errorf("expected 'hi\\n\\nho', got %q", decoded)
	}
}

// TestReverseShadow checks that the shadow font can be reversed correctly.
func TestReverseShadow(t *testing.T) {
	result, err := Render("hello", "shadow")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	tmp := t.TempDir() + "/hello_shadow.txt"
	if err := WriteToFile(tmp, result+"\n"); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "shadow")
	if err != nil {
		t.Fatalf("reverse error: %v", err)
	}
	if decoded != "hello" {
		t.Errorf("expected 'hello', got %q", decoded)
	}
}

// TestReverseThinkertoy checks that the thinkertoy font can be reversed correctly.
func TestReverseThinkertoy(t *testing.T) {
	result, err := Render("hello", "thinkertoy")
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	tmp := t.TempDir() + "/hello_think.txt"
	if err := WriteToFile(tmp, result+"\n"); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "thinkertoy")
	if err != nil {
		t.Fatalf("reverse error: %v", err)
	}
	if decoded != "hello" {
		t.Errorf("expected 'hello', got %q", decoded)
	}
}

// TestReverseEmptyFile checks that reversing an empty file returns an empty string
// without producing an error.
func TestReverseEmptyFile(t *testing.T) {
	tmp := t.TempDir() + "/empty.txt"
	if err := WriteToFile(tmp, ""); err != nil {
		t.Fatalf("write error: %v", err)
	}
	decoded, err := Reverse(tmp, "standard")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decoded != "" {
		t.Errorf("expected empty string, got %q", decoded)
	}
}

// TestReverseFileNotFound checks that reversing a file path that does not exist
// returns an error instead of crashing.
func TestReverseFileNotFound(t *testing.T) {
	if _, err := Reverse("/nonexistent/file.txt", "standard"); err == nil {
		t.Error("expected error for missing file")
	}
}

// TestGroupLines checks that 8 consecutive art lines are grouped into a single group.
func TestGroupLines(t *testing.T) {
	lines := make([]string, 8)
	for i := range lines {
		lines[i] = "row"
	}
	groups := groupLines(lines)
	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}
	if len(groups[0]) != 8 {
		t.Errorf("expected group of 8, got %d", len(groups[0]))
	}
}

// TestGroupLinesWithBlank checks that a blank line between two art blocks
// creates three groups: the first art block, an empty group, and the second art block.
// The empty group in the middle represents a newline in the original text.
func TestGroupLinesWithBlank(t *testing.T) {
	lines := make([]string, 17)
	for i := range lines {
		if i == 8 {
			lines[i] = "" // This blank line becomes the empty group in the middle
		} else {
			lines[i] = "row"
		}
	}
	groups := groupLines(lines)
	if len(groups) != 3 {
		t.Errorf("expected 3 groups, got %d", len(groups))
	}
	if len(groups[1]) != 0 {
		t.Errorf("expected middle group to be empty (blank line), got %d", len(groups[1]))
	}
}

// TestReverseRoundTrip is the big end-to-end check.
// For each input string, it renders to art, saves to a file, reverses the file,
// and checks that the decoded result exactly matches the original input.
// If this test passes, the render and reverse processes are perfectly in sync.
func TestReverseRoundTrip(t *testing.T) {
	inputs := []string{"Hello", "A", "123", "Hello There", "abc xyz"}
	for _, input := range inputs {
		result, err := Render(input, "standard")
		if err != nil {
			t.Fatalf("render error for %q: %v", input, err)
		}
		tmp := t.TempDir() + "/rt.txt"
		if err := WriteToFile(tmp, result+"\n"); err != nil {
			t.Fatalf("write error: %v", err)
		}
		decoded, err := Reverse(tmp, "standard")
		if err != nil {
			t.Fatalf("reverse error for %q: %v", input, err)
		}
		if decoded != input {
			t.Errorf("round-trip failed for %q: got %q", input, decoded)
		}
	}
}
