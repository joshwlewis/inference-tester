# Inference Tester

This project provides two ways to interact with LLM APIs: a CLI and a web server.

## Project Structure

```
.
├── internal/llm/         # Shared LLM client code
│   └── client.go
├── cmd/
│   ├── cli/             # CLI binary
│   │   └── main.go
│   └── server/          # Web server binary
│       └── main.go
└── bin/                 # Compiled binaries
    ├── cli
    └── server
```

## Environment Variables

Both binaries require the following environment variables:

- `INFERENCE_URL` - Base URL of the inference API
- `INFERENCE_KEY` - API key for authentication

The server also supports:
- `PORT` - Server port (default: 8080)

## Building

Build both binaries:

```bash
go build -o bin/cli ./cmd/cli
go build -o bin/server ./cmd/server
```

## Usage

### CLI

The CLI sends a hardcoded message and prints the response:

```bash
export INFERENCE_URL="https://your-api-endpoint.com"
export INFERENCE_KEY="your-api-key"
./bin/cli
```

### Web Server

The server exposes a `/chat` endpoint:

```bash
export INFERENCE_URL="https://your-api-endpoint.com"
export INFERENCE_KEY="your-api-key"
export PORT="8080"  # optional
./bin/server
```

Send a POST request to the `/chat` endpoint:

```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "hello, how are you"}'
```

Optional: specify a different model:

```bash
curl -X POST http://localhost:8080/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "hello, how are you", "model": "claude-opus-4-6"}'
```

Response format:

```json
{
  "response": "I'm doing well, thank you for asking! How can I help you today?"
}
```

Error response format:

```json
{
  "error": "error message here"
}
```
