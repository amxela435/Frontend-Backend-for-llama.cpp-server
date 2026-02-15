package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// Standard OpenAI request structure
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Config struct {
	BaseURL      string `json:"base_url"`
	ModelName    string `json:"model_name"`
}

func main() {
	config, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	// Update the handler to match your curl command
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		
		// 1. Add CORS Headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight "OPTIONS" request
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var chatReq ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&chatReq); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Forward to your actual inference engine (e.g., LocalAI or Ollama)
		response, err := forwardToEngine(config, chatReq)
		if err != nil {
			log.Printf("Engine error: %v", err)
			http.Error(w, "Inference failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	fmt.Println("Proxy running on http://localhost:8087")
	log.Fatal(http.ListenAndServe(":8087", nil))
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	err = json.Unmarshal(data, &c)
	return &c, err
}

func forwardToEngine(config *Config, chatReq ChatRequest) (map[string]interface{}, error) {
	// If the incoming request didn't specify a model, use the one from config
	if chatReq.Model == "" {
		chatReq.Model = config.ModelName
	}

	jsonData, _ := json.Marshal(chatReq)
	
	// Assuming your backend engine also uses the /v1/chat/completions path
	url := fmt.Sprintf("%s/chat/completions", config.BaseURL)
	// ADD THIS LINE TO DEBUG:
    log.Printf("Forwarding request to: %s", url)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result, nil
}