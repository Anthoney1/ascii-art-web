// main.go is the entry point for the ASCII Art Web application.
// It starts an HTTP server, registers URL routes, and handles all
// incoming web requests from the browser.
package main

import (
	"fmt"           // Used to format strings and error messages
	"html/template" // Used to load and render the HTML page template safely
	"log"           // Used to print startup info and fatal errors to the terminal
	"net/http"      // The Go standard library for building HTTP servers
	"strings"       // Used to manipulate and search text strings

	"ascii-art-web/asciiart" // Our own package that does all the art rendering logic
)

// port is the address the server listens on.
// ":8080" means "accept connections on port 8080 from any network interface".
const port = ":8080"

// indexTmpl holds the compiled HTML template for the main page.
// It is loaded once at startup and reused for every request.
// Loading once is more efficient than re-reading the file on every request.
var indexTmpl *template.Template

// TemplateData is the bag of values we pass into the HTML template.
// Every field here corresponds to a {{.FieldName}} placeholder in index.html.
type TemplateData struct {
	Result    template.HTML // The rendered ASCII art (marked safe so <pre> renders correctly)
	ErrMsg    string        // An error message to show in the form (empty = no error)
	InputText string        // The text the user typed, so the form stays filled after submit
	Banner    string        // Which font was selected (standard / shadow / thinkertoy)
}

// renderTemplate sends the HTML page to the browser.
// It sets the HTTP status code first, then fills in the template with data.
// If the template fails to render (very unlikely), it falls back to a plain 500 error.
func renderTemplate(w http.ResponseWriter, data TemplateData, status int) {
	w.WriteHeader(status) // Send the HTTP status code (e.g. 200 OK, 400 Bad Request)

	// Execute fills all the {{.FieldName}} placeholders in index.html with real values
	// and writes the finished HTML directly to the browser response.
	if err := indexTmpl.Execute(w, data); err != nil {
		// If template rendering fails, send a plain error response.
		// This should not happen in normal operation but we handle it defensively.
		http.Error(w, "500 Internal Server Error: template render failed", http.StatusInternalServerError)
		log.Printf("template render error: %v", err) // Log details for debugging
	}
}

// homeHandler handles GET requests to "/" -- the main page.
// It renders the empty form so the user can start typing.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Reject any path that is not exactly "/".
	// Without this check, ALL unmatched URLs would land here because
	// http.HandleFunc("/", ...) matches everything that has no other handler.
	// For example: /favicon.ico, /robots.txt, /anything would all reach here.
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	// Only GET is allowed on the home page.
	// POST, PUT, DELETE etc. should use the /ascii-art route instead.
	if r.Method != http.MethodGet {
		http.Error(w, "400 Bad Request: only GET is allowed on /", http.StatusBadRequest)
		return
	}

	// Render the page with the standard font pre-selected so the form
	// looks correct on the very first load before the user changes anything.
	renderTemplate(w, TemplateData{
		Banner: "standard", // Pre-select the "Standard" font radio button
	}, http.StatusOK)
}

// asciiHandler handles POST requests to "/ascii-art".
// This is called when the user clicks the "Generate" button.
// It validates the inputs, renders the ASCII art, and returns the full page with results.
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	// Only POST is allowed here. The HTML form uses method="POST".
	// Any other method (GET, PUT, etc.) is rejected with a 400.
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request: POST is required for /ascii-art", http.StatusBadRequest)
		return
	}

	// Read each form field from the submitted form data.
	// r.FormValue returns an empty string "" if the field was not sent.
	text := r.FormValue("text")         // The text the user wants to convert
	bannerName := r.FormValue("banner") // Which font to use

	// Refuse to render if the text box is empty -- there is nothing to draw.
	// Return 400 Bad Request because this is the user's error, not the server's.
	if text == "" {
		renderTemplate(w, TemplateData{
			ErrMsg: "Please enter some text before generating.",
			Banner: bannerName, // Keep the selected font so the form stays as-is
		}, http.StatusBadRequest)
		return
	}

	// If no font was submitted (e.g. the form was tampered with), fall back to standard.
	if bannerName == "" {
		bannerName = "standard"
	}

	// Replace the literal two-character sequence backslash-n with a real newline.
	// HTML forms send "\n" as two separate characters '\' and 'n'.
	// We convert them to an actual newline byte so multi-line art works correctly.
	text = strings.ReplaceAll(text, `\n`, "\n")

	// Render the ASCII art using the asciiart package.
	// Render returns the finished art string, or an error if the font file is missing.
	result, err := asciiart.Render(text, bannerName)
	if err != nil {
		// The banner file was not found -- return 404 Not Found.
		// This matches the HTTP status code requirement for missing resources.
		renderTemplate(w, TemplateData{
			ErrMsg:    fmt.Sprintf("Banner '%s' not found.", bannerName),
			InputText: text,
			Banner:    bannerName,
		}, http.StatusNotFound)
		return
	}

	// Everything worked -- render the page with the art result.
	// template.HTML tells Go's template engine: do not escape this string.
	// Without this, the <pre> block would show escaped characters instead of art.
	renderTemplate(w, TemplateData{
		Result:    template.HTML(result), // Mark the art as safe HTML
		InputText: text,
		Banner:    bannerName,
	}, http.StatusOK)
}

// main is the program entry point. Go always starts here.
func main() {

	// Load and compile the HTML template from disk.
	// ParseFiles reads templates/index.html and compiles it into an in-memory structure.
	// This must succeed before we start the server -- if the file is missing or has
	// a syntax error, we stop immediately with a clear error message.
	var err error
	indexTmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("Could not parse templates/index.html: %v", err) // Fatal = print and exit
	}
	log.Println("Template compiled: templates/index.html") // Confirm template loaded OK

	// Register the URL routes.
	// Each call maps a URL path to the function that handles requests to that path.
	http.HandleFunc("/", homeHandler)           // Home page -- serves the empty form
	http.HandleFunc("/ascii-art", asciiHandler) // Generate endpoint -- handles POST

	// Print a startup message so the user knows the server is running.
	fmt.Printf("\n  ASCII Art Web running.\n  Open: http://localhost%s\n\n", port)

	// Start the HTTP server. ListenAndServe blocks forever until the program is stopped.
	// If the port is already in use or there is another startup error, we log and exit.
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
