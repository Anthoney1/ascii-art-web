# `main.go` — Deep Dive Code Documentation
### ASCII Art Web Server · Go Standard Library

---

## Table of Contents

1. [Package Declaration](#1-package-declaration)
2. [Import Block](#2-import-block)
3. [PageData Struct](#3-pagedata-struct)
4. [loadBanner()](#4-loadbanner)
5. [generateASCII()](#5-generateascii)
6. [renderTemplate()](#6-rendertemplate)
7. [homeHandler()](#7-homehandler)
8. [asciiHandler()](#8-asciihandler)
9. [main()](#9-main)
10. [Execution Flow Summary](#10-execution-flow-summary)

---

## 1. Package Declaration

```go
package main
```

Every Go source file begins with a `package` declaration. This line tells the Go compiler that this file belongs to the **`main` package** — a special, reserved package name in Go.

The `main` package has a unique role: it is the **entry point** of a compiled Go program. When you run `go run main.go` or build and execute the binary, the Go runtime looks specifically for a `main` package containing a `main()` function. Without this declaration, the compiler would treat this file as a library, not an executable.

**Key point:** A project can have many packages (e.g. `package utils`, `package models`), but only one `package main` with one `func main()` can exist as the program's entry point.

---

## 2. Import Block

```go
import (
    "bufio"
    "fmt"
    "html/template"
    "net/http"
    "os"
    "strings"
)
```

The `import` statement pulls external packages into scope so the code can use their exported identifiers (functions, types, constants). Go enforces **zero unused imports** — if you import a package and never use it, the compiler throws a fatal error. This keeps codebases lean and intentional.

Each imported package and its role:

| Package | Role in this program |
|---|---|
| `bufio` | Provides buffered I/O. Used to read the banner `.txt` files line by line efficiently without loading the entire file into memory at once. |
| `fmt` | Formatting and printing. Used to print the server startup message to the terminal via `fmt.Println`. |
| `html/template` | Go's HTML-aware templating engine. Parses `.html` template files and safely injects data into them, automatically escaping values to prevent XSS (Cross-Site Scripting) attacks. |
| `net/http` | The complete HTTP client and server library. Provides everything needed to create routes, handle requests, write responses, and serve over TCP. |
| `os` | Operating system interface. Used to open files from disk (`os.Open`) and inspect error types (`os.IsNotExist`). |
| `strings` | String manipulation utilities. Used here for `strings.Builder` (efficient string concatenation) and `strings.Split` (splitting input text on newlines). |

> **Why `html/template` instead of `text/template`?**
> Both packages offer the same templating syntax, but `html/template` automatically HTML-escapes any data injected into the template. This means if a user submits `<script>alert('xss')</script>` as their text, it gets rendered as harmless characters — not executed as code. Always use `html/template` when serving web content.

---

## 3. PageData Struct

```go
type PageData struct {
    Result string
    Error  string
}
```

### What is a struct?
A `struct` in Go is a composite data type — a named collection of fields, each with its own type. It is Go's primary mechanism for grouping related data together, roughly analogous to classes in object-oriented languages (but without methods or inheritance attached to the definition itself).

### What does `PageData` represent?
`PageData` is a **data-transfer object** — its sole purpose is to carry information from the server-side handler functions into the HTML template. When Go's `html/template` engine renders `index.html`, it receives a value of type `PageData` and can read its fields using the `{{.Result}}` and `{{.Error}}` template syntax.

```go
// In the Go handler:
tmpl.Execute(w, PageData{Result: "Hello World ASCII art..."})

// In the HTML template:
{{if .Result}}
  <pre>{{.Result}}</pre>
{{end}}
```

### Field breakdown:

**`Result string`**
Holds the final generated ASCII art string. This is the multi-line block of characters that represents the user's input rendered in their chosen banner style. It is populated only on a successful POST request.

**`Error string`**
Holds a human-readable error message to display to the user when something goes wrong — for example, if they submit empty input, choose an invalid banner, or if a banner file is missing from disk. When no error has occurred, this field remains an empty string (`""`), and the template's `{{if .Error}}` block is skipped.

> **Why exported fields (capital letters)?**
> In Go, identifiers starting with a capital letter are **exported** — they are visible and accessible from other packages. Go's `html/template` package is a separate package, so it can only access struct fields that are exported. If you wrote `result` (lowercase), the template engine would silently see an empty value.

---

## 4. `loadBanner()`

```go
func loadBanner(name string) (map[rune][]string, error) {
```

### Function signature breakdown

`func` — keyword that declares a function.

`loadBanner` — the function's name. By Go convention, it is **unexported** (lowercase first letter), meaning it is only accessible within this `main` package — it is an internal helper, not part of a public API.

`(name string)` — the parameter list. Accepts a single argument `name` of type `string`. This will be `"standard"`, `"shadow"`, or `"thinkertoy"`, and is used to construct the file path.

`(map[rune][]string, error)` — the return types. Go functions can return multiple values. This function returns:
- A `map[rune][]string`: a mapping from each character (represented as a `rune`) to a slice of 8 strings — the 8 rows of ASCII art for that character.
- An `error`: if anything goes wrong (file not found, read failure), a non-nil error is returned. If everything succeeds, this is `nil`.

---

```go
    file, err := os.Open("banners/" + name + ".txt")
```

`os.Open` opens a file at the given path for reading. It returns two values: a `*os.File` (a file handle) and an `error`. The `:=` operator is Go's **short variable declaration** — it declares and assigns `file` and `err` in one step, inferring their types automatically.

The path is constructed by string concatenation: for `name = "standard"`, the path becomes `"banners/standard.txt"`.

---

```go
    if err != nil {
        return nil, err
    }
    defer file.Close()
```

**Error check:** In Go, errors are values. After any operation that can fail, you check if the error is `nil` (no error) or non-nil (something went wrong). If `os.Open` failed (e.g. the file doesn't exist), `err` is non-nil and the function immediately returns `nil` (no map) and the error to the caller.

**`defer file.Close()`:** The `defer` keyword schedules `file.Close()` to run when the surrounding function (`loadBanner`) returns — regardless of whether it returns normally or due to an error. This is Go's idiomatic way of ensuring resources like file handles, database connections, and network sockets are always released, preventing resource leaks.

---

```go
    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
```

`var lines []string` declares an empty string slice.

`bufio.NewScanner(file)` creates a buffered scanner that reads from the file. Buffered reading is far more efficient than reading one byte at a time — it reads larger chunks and serves them from memory.

The `for scanner.Scan()` loop advances the scanner one line at a time. `scanner.Scan()` returns `true` as long as there is another line to read, and `false` at EOF (end of file). On each iteration, `scanner.Text()` returns the current line as a string (without the trailing newline), which is appended to the `lines` slice.

After this loop, `lines` contains every line of the banner file as individual strings.

---

```go
    chars := make(map[rune][]string)
    charIndex := 32
    i := 1
```

`make(map[rune][]string)` allocates and initialises an empty map. In Go, maps must be initialised with `make` before writing to them — a nil map panics on write.

**`charIndex := 32`** — Banner files encode printable ASCII characters starting at ASCII code 32, which is the space character `' '`. We track which character we are currently building with this integer counter.

**`i := 1`** — We start reading from line index `1`, not `0`. This skips the leading blank line that all banner `.txt` files begin with.

---

```go
    for i+8 <= len(lines) {
        chars[rune(charIndex)] = lines[i : i+8]
        charIndex++
        i += 9
    }
    return chars, nil
```

This loop is the core of the banner parsing algorithm.

**`i+8 <= len(lines)`** — The loop condition ensures we only proceed when there are at least 8 more lines available to read. Each ASCII character is represented by exactly 8 rows of art.

**`chars[rune(charIndex)] = lines[i : i+8]`** — Stores the 8-line slice for the current character. `rune(charIndex)` converts the integer (e.g. `65`) to a `rune` (Go's Unicode code point type, an alias for `int32`), giving us the character `'A'`. `lines[i : i+8]` is a **slice expression** — it creates a view into the `lines` slice from index `i` up to (but not including) `i+8`, i.e. exactly 8 elements.

**`charIndex++`** — Advances to the next ASCII character.

**`i += 9`** — Skips 8 lines of art plus 1 blank separator line that divides each character in the file.

**`return chars, nil`** — Returns the completed map and `nil` for the error (success).

---

## 5. `generateASCII()`

```go
func generateASCII(text, bannerName string) (string, error) {
```

This function is the engine of the application. It accepts the user's input `text` and a `bannerName`, and returns the fully assembled ASCII art string.

`text, bannerName string` — Go allows consecutive parameters of the same type to share a type annotation. Both are `string`.

---

```go
    chars, err := loadBanner(bannerName)
    if err != nil {
        return "", err
    }
```

Calls `loadBanner` to get the character map for the chosen banner. If loading fails (e.g. file missing), the error is propagated upward to the caller using `return "", err`. The empty string `""` is the zero value for the return's `string`. This pattern — checking and bubbling up errors immediately — is the standard Go error handling idiom.

---

```go
    var sb strings.Builder
```

`strings.Builder` is Go's recommended way to build strings incrementally. Repeatedly concatenating strings with `+` is inefficient because strings in Go are immutable — each `+` allocates a new string. A `strings.Builder` maintains an internal byte buffer and only allocates the final string once when `.String()` is called, making it significantly faster for large outputs.

---

```go
    for _, line := range strings.Split(text, "\r\n") {
```

`strings.Split(text, "\r\n")` splits the user's input on Windows-style line endings (`\r\n` — carriage return + newline). This is important because HTML form `<textarea>` fields send `\r\n` as newlines on most browsers, not just `\n`. Splitting on `\r\n` ensures multi-line input is handled correctly.

`for _, line := range` — a `range` loop over the resulting slice of lines. The `_` (blank identifier) discards the index, since we only need each `line` value.

---

```go
        if line == "" {
            sb.WriteString("\n")
            continue
        }
```

If the current line is empty (the user pressed Enter to create a blank line), we write a raw newline into the builder and `continue` to the next iteration. Without this, blank lines would be silently lost from the output. This preserves the intentional vertical spacing in the user's input.

---

```go
        for row := 0; row < 8; row++ {
            for _, ch := range line {
                if art, ok := chars[ch]; ok {
                    sb.WriteString(art[row])
                }
            }
            sb.WriteString("\n")
        }
```

This nested loop is where the ASCII art is woven together, row by row.

**Outer loop (`row` 0–7):** Each character in a banner is 8 rows tall. To render a word, we must first write all characters' row 0 side by side, then all characters' row 1 side by side, and so on through row 7. This produces the correct horizontal alignment.

**Inner loop (`for _, ch := range line`):** Iterates over each character in the current line. In Go, `range` over a string yields `rune` values (Unicode code points), handling multi-byte UTF-8 characters correctly.

**`if art, ok := chars[ch]; ok`** — This is a **map lookup with existence check**. In Go, reading from a map returns two values: the value itself (`art`) and a boolean (`ok`) indicating whether the key existed. If `ok` is `false`, the character has no art entry (e.g. an emoji or a character above ASCII 126) and is silently skipped. This prevents panics on unsupported characters.

**`sb.WriteString(art[row])`** — Writes the current row of the current character's art into the builder.

**`sb.WriteString("\n")`** — After writing all characters for a given row, a newline is appended to end that row of output.

---

```go
    return sb.String(), nil
```

`.String()` finalises the builder and returns the accumulated string. `nil` signals no error occurred.

---

## 6. `renderTemplate()`

```go
func renderTemplate(w http.ResponseWriter, data PageData, status int) {
```

A **shared helper function** that centralises the repeated work of parsing the template, writing the HTTP status code, and executing the template with data. Without this, `homeHandler` and `asciiHandler` would each duplicate the same 5–6 lines of template-rendering code.

`w http.ResponseWriter` — the interface through which the server writes the HTTP response back to the client (sets headers, status codes, and the response body).

`data PageData` — the struct that will be injected into the HTML template.

`status int` — the HTTP status code to send (e.g. `200`, `400`, `404`, `500`).

---

```go
    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
        return
    }
```

`template.ParseFiles` reads and parses the specified HTML template file from disk, returning a `*template.Template`. The template is parsed on **every request** rather than once at startup — this simplifies development (no need to restart the server after editing the HTML) but is less efficient for production.

If parsing fails (e.g. the file was deleted or has a syntax error), `http.Error` sends a plain-text `500` response directly and the function returns early.

---

```go
    w.Header().Set("Content-Type", "text/html")
    w.WriteHeader(status)
    tmpl.Execute(w, data)
```

**`w.Header().Set("Content-Type", "text/html")`** — Sets the `Content-Type` response header before writing any body content. This tells the browser how to interpret the response body — as HTML to be rendered, not plain text to be displayed raw.

> **Critical ordering rule:** In Go's `net/http`, headers **must** be set before calling `WriteHeader`. Once `WriteHeader` is called, the headers are flushed and can no longer be modified.

**`w.WriteHeader(status)`** — Sends the HTTP status line (e.g. `HTTP/1.1 200 OK`) with the provided status code. Calling this before writing the body is what ensures the browser and HTTP clients receive the correct status code.

**`tmpl.Execute(w, data)`** — Executes the parsed template, writing the rendered HTML directly into `w`. The `data` argument (of type `PageData`) becomes the `.` (dot) context in the template, making `.Result` and `.Error` accessible within `{{...}}` template expressions.

---

## 7. `homeHandler()`

```go
func homeHandler(w http.ResponseWriter, r *http.Request) {
```

All HTTP handler functions in Go must match the signature `func(http.ResponseWriter, *http.Request)`. This is enforced by the `http.HandlerFunc` type.

`r *http.Request` — a pointer to the incoming HTTP request, containing everything about it: URL, method, headers, form data, cookies, and more.

---

```go
    if r.URL.Path != "/" {
        http.Error(w, "404 Not Found", http.StatusNotFound)
        return
    }
```

This is a critical guard. When you register `"/"` as a route in Go's default HTTP mux with `http.HandleFunc("/", ...)`, it acts as a **catch-all** — it matches not just `/` but also `/anything/else`. Without this check, visiting `/nonexistent-page` would silently return a 200 with the home page instead of the correct 404.

This line enforces **strict path matching**: only the exact path `/` returns the home page. Any other path gets a 404.

---

```go
    renderTemplate(w, PageData{}, http.StatusOK)
}
```

On a clean GET to `/`, there is no result and no error to display — so `PageData{}` is passed with both fields as their zero values (empty strings). The template's `{{if .Result}}` and `{{if .Error}}` blocks will both evaluate to false, rendering just the form.

`http.StatusOK` is the constant `200` — all constants from the `net/http` package like `http.StatusOK`, `http.StatusBadRequest`, etc. are preferred over raw integers for readability and correctness.

---

## 8. `asciiHandler()`

```go
func asciiHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "400 Bad Request", http.StatusBadRequest)
        return
    }
```

`r.Method` holds the HTTP method of the incoming request as a string (e.g. `"GET"`, `"POST"`). `http.MethodPost` is the constant `"POST"`.

This guard ensures the `/ascii-art` endpoint only accepts POST requests. If someone navigates to `http://localhost:8080/ascii-art` in their browser (a GET), they receive a `400 Bad Request` immediately. This is correct REST semantics: the endpoint exists to receive form submissions, not to serve pages.

---

```go
    text := r.FormValue("text")
    banner := r.FormValue("banner")
```

`r.FormValue` parses the request's body as URL-encoded form data (the format HTML forms use with `method="POST"`) and returns the value for the named field. If the field is absent, it returns an empty string `""`.

`"text"` corresponds to the `<textarea name="text">` element in the HTML form.
`"banner"` corresponds to the `<input type="radio" name="banner">` group.

---

```go
    if text == "" || banner == "" {
        renderTemplate(w, PageData{Error: "Text and banner are required."}, http.StatusBadRequest)
        return
    }
```

Input validation. If the user somehow submits the form with an empty text field or no banner selected, we return a `400 Bad Request` with a user-friendly error message rendered inside the page (rather than a plain-text error). The `||` (logical OR) means: if *either* field is empty, reject the request.

---

```go
    valid := map[string]bool{"standard": true, "shadow": true, "thinkertoy": true}
    if !valid[banner] {
        renderTemplate(w, PageData{Error: "Invalid banner selected."}, http.StatusBadRequest)
        return
    }
```

A **whitelist validation** using a map as a set. Even though the HTML only presents three radio button options, an attacker could craft a raw POST request with any `banner` value (e.g. `banner=../../etc/passwd`). This check ensures the server only accepts the three known valid banner names.

`valid[banner]` returns the boolean value for the key (e.g. `valid["standard"]` → `true`). If the key doesn't exist in the map, Go returns the zero value for `bool`, which is `false` — so any unknown banner name is automatically rejected. `!valid[banner]` means "if the banner is NOT in our valid set".

---

```go
    result, err := generateASCII(text, banner)
    if err != nil {
        if os.IsNotExist(err) {
            renderTemplate(w, PageData{Error: "Banner file not found."}, http.StatusNotFound)
            return
        }
        renderTemplate(w, PageData{Error: "Internal server error."}, http.StatusInternalServerError)
        return
    }
```

Calls `generateASCII` with the validated inputs. If an error is returned, it is inspected:

**`os.IsNotExist(err)`** — This is Go's way of checking whether an error indicates a missing file. It returns `true` if the underlying error is a "no such file or directory" error. In that case, we return a `404 Not Found` — the banner file genuinely doesn't exist on disk. This is semantically different from a `500`, which implies an unexpected failure.

If the error is any other kind (unexpected I/O failure, permissions issue, etc.), we fall through to the `500 Internal Server Error` response.

---

```go
    renderTemplate(w, PageData{Result: result}, http.StatusOK)
}
```

On success, the generated ASCII art string is placed in `PageData.Result` and passed to the template with a `200 OK` status. The template's `{{if .Result}}` block will render the `<pre>` block containing the art.

---

## 9. `main()`

```go
func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/ascii-art", asciiHandler)
    fmt.Println("Server running at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```

`func main()` is the program's entry point — the first function executed when the binary runs.

---

**`http.HandleFunc("/", homeHandler)`**
Registers `homeHandler` as the handler for the `"/"` route on Go's **default HTTP multiplexer** (`http.DefaultServeMux`). A multiplexer (mux) is essentially a router — it receives every incoming HTTP request and dispatches it to the appropriate handler function based on the URL path.

**`http.HandleFunc("/ascii-art", asciiHandler)`**
Registers `asciiHandler` for the `"/ascii-art"` path. This is the endpoint the HTML form submits to via `action="/ascii-art" method="POST"`.

---

**`fmt.Println("Server running at http://localhost:8080")`**
Prints a startup message to standard output (the terminal). This is purely informational — it lets the developer know the server started successfully and where to open it.

---

**`http.ListenAndServe(":8080", nil)`**
This is the call that **starts the HTTP server**. It binds to port `8080` on all available network interfaces and begins listening for incoming TCP connections.

`":8080"` — the address string. The format is `"host:port"`. Omitting the host (just `":8080"`) means listen on all interfaces (`0.0.0.0:8080`).

`nil` — the second argument is the HTTP handler. Passing `nil` tells `ListenAndServe` to use `http.DefaultServeMux` — the same mux we registered our routes on with `http.HandleFunc`.

`http.ListenAndServe` is a **blocking call** — it runs forever, handling requests in a loop. Each incoming request is dispatched to a new goroutine automatically by Go's HTTP library, meaning the server handles multiple requests concurrently without any explicit threading code.

> **Note on error handling:** In production code, you would write:
> ```go
> if err := http.ListenAndServe(":8080", nil); err != nil {
>     log.Fatal(err)
> }
> ```
> `ListenAndServe` only returns if it encounters a fatal error (e.g. port already in use). Ignoring this, as the current code does, means a startup failure would produce no visible error message.

---

## 10. Execution Flow Summary

The following is the complete lifecycle of a user request, from browser to ASCII art:

```
Browser sends POST /ascii-art
        │
        ▼
http.ListenAndServe receives the TCP connection
        │
        ▼
DefaultServeMux matches "/ascii-art" → asciiHandler()
        │
        ├─ Method check (must be POST)
        ├─ FormValue extraction (text, banner)
        ├─ Input validation (non-empty, whitelisted)
        │
        ▼
generateASCII(text, banner)
        │
        ▼
loadBanner(banner)
        │
        ├─ os.Open("banners/shadow.txt")
        ├─ bufio.Scanner reads all lines
        └─ Builds map[rune][]string (character → 8-line art)
        │
        ▼
For each line of input:
  For row 0 → 7:
    For each character in line:
      Append chars[ch][row] to strings.Builder
    Append "\n"
        │
        ▼
renderTemplate(w, PageData{Result: asciiArt}, 200)
        │
        ├─ template.ParseFiles("templates/index.html")
        ├─ w.Header().Set("Content-Type", "text/html")
        ├─ w.WriteHeader(200)
        └─ tmpl.Execute(w, data) → HTML with ASCII art in <pre>
        │
        ▼
Browser renders the page with the ASCII art result
```

---

*Documentation generated for ascii-art-web · Go 1.21+ · Standard Library only*