package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type RawEvent map[string]interface{}

type FinalEvent struct {
	Event           string               `json:"event"`
	EventType       string               `json:"event_type"`
	AppID           string               `json:"app_id"`
	UserID          string               `json:"user_id"`
	MessageID       string               `json:"message_id"`
	PageTitle       string               `json:"page_title"`
	PageURL         string               `json:"page_url"`
	BrowserLanguage string               `json:"browser_language"`
	ScreenSize      string               `json:"screen_size"`
	Attributes      map[string]Attribute `json:"attributes"`
	Traits          map[string]Attribute `json:"traits"`
}

type Attribute struct {
	Value string `json:"value"`
	Type  string `json:"type"`
}

var eventChannel = make(chan RawEvent, 100)

func main() {
	go startWorker()
	http.HandleFunc("/event", handleEvent)
	fmt.Println("🚀 Golang Event Server running at http://localhost:8080/event")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var raw RawEvent
	if err := json.Unmarshal(body, &raw); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	eventChannel <- raw
	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, "✅ Event queued for processing.")
}

func startWorker() {
	for raw := range eventChannel {
		go processEvent(raw)
	}
}

func processEvent(raw RawEvent) {
	final := FinalEvent{
		Attributes: make(map[string]Attribute),
		Traits:     make(map[string]Attribute),
	}

	final.Event = getString(raw, "ev")
	final.EventType = getString(raw, "et")
	final.AppID = getString(raw, "id")
	final.UserID = getString(raw, "uid")
	final.MessageID = getString(raw, "mid")
	final.PageTitle = getString(raw, "t")
	final.PageURL = getString(raw, "p")
	final.BrowserLanguage = getString(raw, "l")
	final.ScreenSize = getString(raw, "sc")

	for i := 1; i <= 20; i++ {
		k := getString(raw, fmt.Sprintf("atrk%d", i))
		v := getString(raw, fmt.Sprintf("atrv%d", i))
		t := getString(raw, fmt.Sprintf("atrt%d", i))
		if k != "" {
			final.Attributes[k] = Attribute{Value: v, Type: t}
		}
	}

	for i := 1; i <= 20; i++ {
		k := getString(raw, fmt.Sprintf("uatrk%d", i))
		v := getString(raw, fmt.Sprintf("uatrv%d", i))
		t := getString(raw, fmt.Sprintf("uatrt%d", i))
		if k != "" {
			final.Traits[k] = Attribute{Value: v, Type: t}
		}
	}

	jsonData, err := json.MarshalIndent(final, "", "  ")
	if err != nil {
		log.Println("❌ JSON marshalling failed:", err)
		return
	}

	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		webhookURL = "https://webhook.site/your-unique-url-here"
	}

	resp, err := http.Post(webhookURL, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		log.Println("⚠️ Error posting to webhook:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("✅ Event sent successfully to webhook.site")
	fmt.Println(string(jsonData))
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		switch v := val.(type) {
		case string:
			return v
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		default:
			return fmt.Sprintf("%v", v)
		}
	}
	return ""
}