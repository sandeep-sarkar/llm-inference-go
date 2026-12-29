package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func main() {
	payload := strings.NewReader(`{
	"model": "llama3.2:3b",
	"prompt": "In one sentence, describe a fictional robot that sorts blue and green blocks.",
	"stream": true
	}`)

	client := &http.Client{Timeout: 2 * time.Minute}

	started := time.Now()
	resp, err := client.Post("http://localhost:11434/api/generate", "application/json", payload)
	if err != nil {
		log.Fatalf("send Ollama request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Ollama returned %s", resp.Status)
	}

	var firstTextAt time.Time

	text, outputTokens, err := readOllamaStream(resp.Body, func() {
		firstTextAt = time.Now()
	})
	if err != nil {
		log.Fatal(err)
	}
	elapsed := time.Since(started)
	fmt.Println(text)
	fmt.Printf("Output tokens: %d\n", outputTokens)
	fmt.Printf("End-to-end latency: %s\n", elapsed.Round(time.Millisecond))

	if !firstTextAt.IsZero() {
		fmt.Printf("Time to first text: %s\n", firstTextAt.Sub(started).Round(time.Millisecond))
	}
}
