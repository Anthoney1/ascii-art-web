package main

import (
	"bufio"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	Result string
	Error  string
}

func loadBanner(name string) (map[rune][]string, error) {
	file, err := os.Open("banners/" + name + ".txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Banner files start with a blank line, then 8 lines per char + 1 blank separator
	// Characters begin at ASCII 32 (space)
	chars := make(map[rune][]string)
	charIndex := 32
	i := 1 // skip leading blank line
	for i+8 <= len(lines) {
		chars[rune(charIndex)] = lines[i : i+8]
		charIndex++
		i += 9 // 8 lines of art + 1 blank separator
	}
	return chars, nil
}

func generateASCII(text, bannerName string) (string, error) {
	chars, err := loadBanner(bannerName)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	for _, line := range strings.Split(text, "\r\n") {
		if line == "" {
			sb.WriteString("\n")
			continue
		}
		for row := 0; row < 8; row++ {
			for _, ch := range line {
				if art, ok := chars[ch]; ok {
					sb.WriteString(art[row])
				}
			}
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

func renderTemplate(w http.ResponseWriter, data PageData, status int) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	tmpl.Execute(w, data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	renderTemplate(w, PageData{}, http.StatusOK)
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" || banner == "" {
		renderTemplate(w, PageData{Error: "Text and banner are required."}, http.StatusBadRequest)
		return
	}

	valid := map[string]bool{"standard": true, "shadow": true, "thinkertoy": true}
	if !valid[banner] {
		renderTemplate(w, PageData{Error: "Invalid banner selected."}, http.StatusBadRequest)
		return
	}

	result, err := generateASCII(text, banner)
	if err != nil {
		if os.IsNotExist(err) {
			renderTemplate(w, PageData{Error: "Banner file not found."}, http.StatusNotFound)
			return
		}
		renderTemplate(w, PageData{Error: "Internal server error."}, http.StatusInternalServerError)
		return
	}

	renderTemplate(w, PageData{Result: result}, http.StatusOK)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)
	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}