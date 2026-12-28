# LLM Inference in Go

A Go learning project for streaming the same synthetic prompt through Ollama, Claude, and OpenAI. The project measures client-observed time to first text and end-to-end latency alongside provider-reported token usage.

## First milestone

Implement an Ollama stream decoder that accepts an `io.Reader`. Use `testdata/ollama-stream.ndjson` to verify it emits `The robot sorts blue and green blocks.` and returns `eval_count: 9`. Preserve the leading spaces in text fragments. If the stream ends before `done: true`, report an interruption.

After the offline decoder works, pass it a live HTTP response body from Ollama. Then add Claude and OpenAI using a shared server-sent events reader and provider-specific event handling.

## Experiment prompt

> In one sentence, describe a fictional robot that sorts blue and green blocks.

Use Kaggle Secrets or local environment variables for API credentials.
