package main

import (
	"os"
	"strings"
	"testing"
)

func TestReadOllamaStream(t *testing.T) {
	stream, err := os.Open("testdata/ollama-stream.ndjson")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	firstTextCalls := 0

	text, count, err := readOllamaStream(stream, func() {
		firstTextCalls++
	})

	if err != nil {
		t.Fatal(err)
	}

	if want := "The robot sorts blue and green blocks."; text != want {
		t.Errorf("text = %q, want %q", text, want)
	}

	if count != 9 {
		t.Errorf("eval_count = %d, want 9", count)
	}
}

func TestReadOllamaStreamInterrupted(t *testing.T) {
	stream := strings.NewReader(`{"response":"The", "done":false}` + "\n")

	if _, _, err := readOllamaStream(stream, nil); err == nil {
		t.Fatal("expected an error when the stream ends before done")
	}
}
