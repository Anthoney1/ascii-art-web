# ASCII Art Web

## Description
A web-based GUI for generating ASCII art from text using three classic banner styles: Standard, Shadow, and Thinkertoy.

## Authors
- Anthony Iwueze (@aiwueze)
- Jeremiah Uchechukwu (@juchechu)
- Abdulmalik Ojo (@abojo)



## Usage

### Run the server
```bash
go run main.go
```
Then open [http://localhost:8080](http://localhost:8080) in your browser.

### How to use
1. Type your text in the input field
2. Select a banner style
3. Click **Generate Ascii-Art**

## Implementation details

### Algorithm
1. The banner `.txt` files are stored in `banners/`. Each file encodes printable ASCII characters (starting from space, ASCII 32) as 8-line tall art blocks, separated by a blank line.
2. On a POST to `/ascii-art`, the server reads the chosen banner file and builds a `map[rune][]string` — one 8-line slice per character.
3. The input text is split on newlines. For each line, all 8 rows are assembled by concatenating each character's corresponding art row, producing the final ASCII image.
4. The result is passed to the HTML template and rendered in a `<pre>` block.

### HTTP status codes
| Code | When |
|------|------|
| 200  | Successful render |
| 400  | Missing/invalid form data |
| 404  | Unknown route or missing banner file |
| 500  | Template parse failure or unhandled error |