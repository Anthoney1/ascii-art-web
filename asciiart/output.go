// output.go handles saving ASCII art to a plain text file on disk.
// It provides one simple public function: WriteToFile.
// The rest of the program (main.go) calls this when the user requests a file download.
package asciiart

import (
	"fmt" // Used to create descriptive error messages
	"os"  // Provides the file-writing function and file permission constants
)

// WriteToFile saves the given text content to a file at the specified path.
//
// Behaviour:
//   - If the file does NOT exist yet, it is created automatically.
//   - If the file DOES already exist, its entire contents are REPLACED (overwritten).
//     Nothing from the old file is kept — it's a clean write, not an append.
//
// Parameters:
//
//	filename = the path where the file should be written,
//	           e.g. "output.txt" or "art/hello.txt"
//	content  = the text to write into the file
//
// Note on the trailing newline:
//
//	The caller (main.go) appends a "\n" to the content before passing it here.
//	This function writes the content exactly as received — it does NOT add
//	any extra characters. This keeps the responsibility clear and simple.
//
// File permission 0644 explained (Unix/Linux permission bits):
//
//	The number is in octal (base 8). Each digit controls a group of users:
//	  6 (110 in binary) = owner can READ and WRITE
//	  4 (100 in binary) = group members can only READ
//	  4 (100 in binary) = everyone else can only READ
//	This is the standard safe permission for user-created files.
func WriteToFile(filename, content string) error {

	// os.WriteFile writes the content to the file in one atomic operation.
	// []byte(content) converts the text string into a byte slice,
	// because that's the format the OS expects when writing file data.
	// 0644 is the file permission (see explanation above).
	err := os.WriteFile(filename, []byte(content), 0644)

	if err != nil {
		// Something went wrong. Common reasons:
		//   - The directory doesn't exist (e.g. "art/hello.txt" but "art/" folder is missing)
		//   - We don't have write permission in that location
		//   - The disk is full
		// We wrap the error with the filename so the user knows WHICH file caused the problem.
		return fmt.Errorf("could not write to file '%s': %w", filename, err)
		// %w (wrap) means the original OS error is preserved inside our new error,
		// so callers can inspect it further if needed.
	}

	return nil // nil means "no error" in Go — everything went fine
}
