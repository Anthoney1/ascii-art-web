package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// helper: builds a POST request to /ascii-art with form values
func postRequest(text, banner string) *http.Request {
	form := url.Values{}
	form.Set("text", text)
	form.Set("banner", banner)
	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// ── GET / ─────────────────────────────────────────────────────────────────────

func TestGET_Root_Returns200(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	homeHandler(rr, req)
	if rr.Code == http.StatusNotFound {
		t.Errorf("GET / should not return 404, got %d", rr.Code)
	}
}

func TestGET_UnknownPath_Returns404(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rr := httptest.NewRecorder()
	homeHandler(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown path, got %d", rr.Code)
	}
}

// ── POST /ascii-art ───────────────────────────────────────────────────────────

func TestPOST_AsciiArt_RejectsGET_Returns400(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ascii-art", nil)
	rr := httptest.NewRecorder()
	asciiHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for GET on /ascii-art, got %d", rr.Code)
	}
}

func TestPOST_AsciiArt_EmptyText_Returns400(t *testing.T) {
	req := postRequest("", "standard")
	rr := httptest.NewRecorder()
	asciiHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty text, got %d", rr.Code)
	}
}

func TestPOST_AsciiArt_EmptyBanner_Returns400(t *testing.T) {
	req := postRequest("Hello", "")
	rr := httptest.NewRecorder()
	asciiHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty banner, got %d", rr.Code)
	}
}

func TestPOST_AsciiArt_InvalidBanner_Returns400(t *testing.T) {
	req := postRequest("Hello", "fakebanner")
	rr := httptest.NewRecorder()
	asciiHandler(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid banner name, got %d", rr.Code)
	}
}

// standard, shadow and thinkertoy must all pass the validation check
func TestPOST_AsciiArt_ValidBanners_PassValidation(t *testing.T) {
	for _, banner := range []string{"standard", "shadow", "thinkertoy"} {
		t.Run(banner, func(t *testing.T) {
			req := postRequest("Hello", banner)
			rr := httptest.NewRecorder()
			asciiHandler(rr, req)
			if rr.Code == http.StatusBadRequest {
				t.Errorf("banner %q should pass validation but got 400", banner)
			}
		})
	}
}
