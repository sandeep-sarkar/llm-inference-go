package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type OllamaChunk struct {
	Response  string `json:"response"`
	Done      bool   `json:"done"`
	EvalCount int    `json:"eval_count"`
}

func readOllamaStream(r io.Reader, onFirstText func()) (string, int, error) {
	scanner := bufio.NewScanner(r)
	var text strings.Builder

	for scanner.Scan() {
		var chunk OllamaChunk
		if err := json.Unmarshal(scanner.Bytes(), &chunk); err != nil {
			return "", 0, fmt.Errorf("decode Ollama chunk: %w", err)
		}

		if onFirstText != nil && text.Len() == 0 && chunk.Response != "" {
			onFirstText()
		}

		text.WriteString(chunk.Response)
		if chunk.Done {
			return text.String(), chunk.EvalCount, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", 0, fmt.Errorf("read Ollama stream: %w", err)
	}

	return "", 0, fmt.Errorf("Ollama stream ended before done")
}
