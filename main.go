package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	URLs []string `json:"urls"`
}

type Score struct {
	Value int    `json:"value"`
	Mode  string `json:"mode"`
}

type Tag struct {
	Icon    string `json:"icon"`
	Tooltip string `json:"tooltip"`
	Color   int    `json:"color"`
}

type CubelifyResponse struct {
	Score Score `json:"score"`
	Tags  []Tag `json:"tags"`
}

var config Config
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func main() {
	_ = godotenv.Load()

	if err := loadConfig(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5185"
	}

	host := os.Getenv("HOST")
	if host == "" {
		host = "0.0.0.0"
	}

	http.HandleFunc("/cubelify", cubelifyHandler)
	http.HandleFunc("/health", healthHandler)

	addr := fmt.Sprintf("%s:%s", host, port)
	log.Printf("API Merger starting on %s", addr)
	log.Printf("Loaded %d API endpoints", len(config.URLs))

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func loadConfig() error {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.json"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("reading config file: %w", err)
	}

	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("parsing config: %w", err)
	}

	return nil
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func cubelifyHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	name := r.URL.Query().Get("name")
	sources := r.URL.Query().Get("sources")

	if id == "" || name == "" {
		http.Error(w, `{"error": "missing id or name parameter"}`, http.StatusBadRequest)
		return
	}

	formattedURLs := make([]string, len(config.URLs))
	for i, url := range config.URLs {
		formattedURLs[i] = formatURL(url, id, name, sources)
	}

	responses := fetchAllAPIs(formattedURLs, r.Header)
	merged := mergeResponses(responses)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(merged)
}

func formatURL(url, id, name, sources string) string {
	// Handle {{variable}} format (double braces)
	url = strings.ReplaceAll(url, "{{id}}", id)
	url = strings.ReplaceAll(url, "{{name}}", name)
	url = strings.ReplaceAll(url, "{{sources}}", sources)

	// Handle {variable} format (single braces)
	url = strings.ReplaceAll(url, "{id}", id)
	url = strings.ReplaceAll(url, "{name}", name)
	url = strings.ReplaceAll(url, "{sources}", sources)

	return url
}

func fetchAllAPIs(urls []string, originalHeaders http.Header) []CubelifyResponse {
	var wg sync.WaitGroup
	responses := make([]CubelifyResponse, len(urls))

	for i, url := range urls {
		wg.Add(1)
		go func(idx int, apiURL string) {
			defer wg.Done()
			responses[idx] = fetchAPI(apiURL, originalHeaders)
		}(i, url)
	}

	wg.Wait()
	return responses
}

func fetchAPI(url string, originalHeaders http.Header) CubelifyResponse {
	errorResponse := func(msg string) CubelifyResponse {
		return CubelifyResponse{
			Score: Score{Value: 0, Mode: "add"},
			Tags: []Tag{{
				Icon:    "mdi-alert-circle",
				Tooltip: msg,
				Color:   13959168,
			}},
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return errorResponse(fmt.Sprintf("request creation failed: %v", err))
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (net/http; API-Merger/1.0) axlecoffee/3.7.8")
	for key, values := range originalHeaders {
		lowerKey := strings.ToLower(key)
		if lowerKey == "host" || lowerKey == "accept-encoding" || lowerKey == "user-agent" {
			continue
		}
		for _, v := range values {
			req.Header.Add(key, v)
		}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return errorResponse(fmt.Sprintf("request failed: %v", err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errorResponse(fmt.Sprintf("failed to read response: %v", err))
	}

	if resp.StatusCode != http.StatusOK {
		return errorResponse(fmt.Sprintf("%s returned status %d", url, resp.StatusCode))
	}

	var result CubelifyResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return errorResponse(fmt.Sprintf("failed to parse response: %v", err))
	}

	return result
}

func mergeResponses(responses []CubelifyResponse) CubelifyResponse {
	merged := CubelifyResponse{
		Score: Score{Value: 0, Mode: "add"},
		Tags:  []Tag{},
	}

	for _, resp := range responses {
		merged.Score.Value += resp.Score.Value
		merged.Tags = append(merged.Tags, resp.Tags...)
	}

	return merged
}
