package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ---- Data Store (in-memory) ----
type URLStore struct {
	mu   sync.RWMutex
	urls map[string]string // shortCode -> originalURL
	hits map[string]int    // shortCode -> click count
}

var store = &URLStore{
	urls: make(map[string]string),
	hits: make(map[string]int),
}

// ---- Helpers ----
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(length int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[r.Intn(len(charset))]
	}
	return string(b)
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// ---- Handlers ----

// POST /shorten   {"url": "https://example.com"}
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		jsonResponse(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}

	var body struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
		jsonResponse(w, 400, map[string]string{"error": "Invalid request. Send {\"url\": \"https://...\"}"})
		return
	}

	// Basic URL validation
	if !strings.HasPrefix(body.URL, "http://") && !strings.HasPrefix(body.URL, "https://") {
		jsonResponse(w, 400, map[string]string{"error": "URL must start with http:// or https://"})
		return
	}

	// Generate unique code
	code := generateCode(6)
	store.mu.Lock()
	for _, exists := store.urls[code]; exists; _, exists = store.urls[code] {
		code = generateCode(6)
	}
	store.urls[code] = body.URL
	store.hits[code] = 0
	store.mu.Unlock()

	shortURL := fmt.Sprintf("http://localhost:8080/%s", code)

	jsonResponse(w, 201, map[string]string{
		"original_url": body.URL,
		"short_url":    shortURL,
		"code":         code,
	})
}

// GET /{code}   -> redirect
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	code := strings.TrimPrefix(r.URL.Path, "/")

	store.mu.Lock()
	original, exists := store.urls[code]
	if exists {
		store.hits[code]++
	}
	store.mu.Unlock()

	if !exists {
		jsonResponse(w, 404, map[string]string{"error": "Short URL not found"})
		return
	}

	http.Redirect(w, r, original, http.StatusMovedPermanently)
}

// GET /stats/{code}   -> click stats
func statsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	code := strings.TrimPrefix(r.URL.Path, "/stats/")

	store.mu.RLock()
	original, exists := store.urls[code]
	hits := store.hits[code]
	store.mu.RUnlock()

	if !exists {
		jsonResponse(w, 404, map[string]string{"error": "Code not found"})
		return
	}

	jsonResponse(w, 200, map[string]interface{}{
		"code":         code,
		"original_url": original,
		"clicks":       hits,
		"short_url":    fmt.Sprintf("http://localhost:8080/%s", code),
	})
}

// GET /all   -> list all URLs
func listHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	store.mu.RLock()
	defer store.mu.RUnlock()

	type Entry struct {
		Code        string `json:"code"`
		OriginalURL string `json:"original_url"`
		ShortURL    string `json:"short_url"`
		Clicks      int    `json:"clicks"`
	}

	entries := []Entry{}
	for code, url := range store.urls {
		entries = append(entries, Entry{
			Code:        code,
			OriginalURL: url,
			ShortURL:    fmt.Sprintf("http://localhost:8080/%s", code),
			Clicks:      store.hits[code],
		})
	}

	jsonResponse(w, 200, map[string]interface{}{
		"total": len(entries),
		"urls":  entries,
	})
}

// ---- Router ----
func router(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	switch {
	case path == "/shorten":
		shortenHandler(w, r)
	case path == "/all":
		listHandler(w, r)
	case strings.HasPrefix(path, "/stats/"):
		statsHandler(w, r)
	case path != "/":
		redirectHandler(w, r)
	default:
		jsonResponse(w, 200, map[string]string{
			"message":   "URL Shortener API by Avnish Kumar Chandra",
			"endpoints": "POST /shorten | GET /{code} | GET /stats/{code} | GET /all",
		})
	}
}

func main() {
	http.HandleFunc("/", router)
	fmt.Println("🚀 URL Shortener running on http://localhost:8080")
	fmt.Println("📌 POST /shorten  - Create short URL")
	fmt.Println("📌 GET  /{code}   - Redirect to original")
	fmt.Println("📌 GET  /stats/{code} - View click stats")
	fmt.Println("📌 GET  /all      - List all URLs")
	http.ListenAndServe(":8080", nil)
}
