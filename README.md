# ASCII Art Web

## Description

ASCII Art Web is a web application written in Go that converts plain text into ASCII art and displays it in a browser. It exposes an HTTP server with two endpoints: a GET route that serves the main page and a POST route that receives the user's text and chosen font, renders the ASCII art, and returns the result on the same page.

The application supports three font styles: Standard, Shadow, and Thinkertoy. The main page provides a text input field, radio buttons to select the font, and a submit button that sends a POST request to `/ascii-art`.

All HTTP responses return appropriate status codes: 200 for success, 400 for bad requests, 404 when a template or banner is not found, and 500 for unexpected server errors.

---

## Authors

- Anthony Iwueze (Aiwueze), Jerry Uchechukwu (Juchechukwu) Abdulmalik Ojo (Abojo)

## Usage

**Requirements:** Go 1.21 or later.

```bash
# Enter the project directory
cd ascii-art-web

# Start the server
go run .

# Open in your browser
http://localhost:8080
```

To run the test suite:

```bash
go test ./asciiart/ -v
```

---

## Implementation Details: Algorithm

### 1. Font loading

Each font is stored as a `.txt` file inside `asciiart/banners/`. The files are embedded into the compiled binary at build time using Go's `//go:embed` directive, so no external files are needed at runtime.

Each font file encodes every printable ASCII character from space (code 32) to tilde (code 126) in order. Each character occupies exactly 9 lines: 8 rows of art followed by 1 blank separator line. The file begins with one leading blank line.

`loadBanner` reads the embedded file, normalises Windows line endings to Unix style, then iterates through the file 9 lines at a time, storing each character's 8-row art block in a `map[rune][]string`. This map is the lookup table used by the renderer.

### 2. Rendering

The renderer splits the input on newlines and processes each line separately. For each line it makes 8 passes — one per art row. On each pass it writes the corresponding art row for every character side by side, producing the correct horizontal layout. A `strings.Builder` accumulates the output. A trailing newline is stripped from the final result.

### 3. HTTP layer

The server registers two routes:

| Route | Method | Purpose |
|---|---|---|
| `/` | GET | Serves the main page with an empty form |
| `/ascii-art` | POST | Receives text and banner, renders art, returns the page with results |

The home handler rejects any path that is not exactly `/` with a 404, and any method other than GET with a 400.

The generate handler reads the `text` and `banner` fields from the POST form body, validates that text is not empty (400 if it is), looks up the banner file (404 if not found), renders the art, and passes the result into the HTML template which displays it on the same page.

### 4. Templating

A single HTML template (`templates/index.html`) is compiled once at server startup using Go's `html/template` package. It receives a `TemplateData` struct containing the rendered art, any error message, and the user's previous inputs so the form stays filled after a failed submission. The `{{.Result}}` placeholder in the template displays the finished art inside a `<pre>` block so all spacing is preserved exactly.