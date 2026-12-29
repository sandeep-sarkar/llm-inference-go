# LLM Inference in Go

A Go learning project for streaming the same synthetic prompt through Ollama, Claude, and OpenAI. The project measures client-observed time to first text and end-to-end latency alongside provider-reported token usage.

## Testing

### Offline tests

Install Go and run this from the repository root:

```sh
go test -v ./...
```

The tests use `testdata/ollama-stream.ndjson` to check that the decoder preserves spaces in the generated text, reads the final `eval_count` of 9, and calls the first-text callback once. A separate test checks that a stream ending before `done: true` returns an error. The tests run without an Ollama server.

### Live Ollama test

With Ollama installed, start the service and download the model on Ubuntu:

```sh
sudo systemctl start ollama
ollama pull llama3.2:3b
```

If you run the Go client on a Mac and Ollama on Ubuntu, open a tunnel from the Mac. Replace `user@ubuntu-host` with your SSH login and keep this terminal open:

```sh
ssh -N -o ExitOnForwardFailure=yes \
  -L 127.0.0.1:11434:127.0.0.1:11434 user@ubuntu-host
```

From the repository root on the machine running the Go client, check that the model is listed and run the client:

```sh
curl -fsS http://127.0.0.1:11434/api/tags
go run .
```

The client prints the generated text and three measurements:

- **Output tokens** is Ollama's final `eval_count`.
- **Time to first text** runs from the start of the request to the first non-empty text fragment.
- **End-to-end latency** runs from the start of the request through decoding the final `done: true` event.

The first run can include model loading. Run the client again while `ollama ps` still lists the model to compare with a warm run.

During a live request, `nvidia-smi` showed Ollama's `llama-server` using about 2.5 GiB of VRAM on the GTX 1650.

![nvidia-smi during Ollama inference, showing 44% GPU utilization and 2,504 MiB of VRAM used by llama-server](docs/ollama-gpu-usage.webp)

## Ollama results

The Go client ran on a Mac and reached Ollama on an Ubuntu laptop through an SSH tunnel over Wi-Fi. Ollama ran `llama3.2:3b` (Q4_K_M) entirely on a GeForce GTX 1650 with 4 GiB of VRAM and a 4,096-token context window.

Each run sent the same prompt. The client recorded these timings, and Ollama reported the output token count.

| Run | Time to first text | End-to-end latency | Output tokens |
| --- | ---: | ---: | ---: |
| Initial sample | 2,856 ms | 3,775 ms | 48 |
| Repeat 1 | 174 ms | 881 ms | 37 |
| Repeat 2 | 212 ms | 858 ms | 34 |
| Repeat 3 | 190 ms | 956 ms | 40 |
| Repeat 4 | 87 ms | 913 ms | 43 |

Across the four repeat runs, median time to first text was **182 ms** and median end-to-end latency was **897 ms**. Output length varied from 34 to 43 tokens. These measurements include the network round trip through the SSH tunnel.

## Next providers

Add Claude and OpenAI using a shared server-sent events reader and provider-specific event handling.

## Experiment prompt

> In one sentence, describe a fictional robot that sorts blue and green blocks.
