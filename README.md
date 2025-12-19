# API Merger (Go)

A lightweight microservice that merges multiple Cubelify antisniper API responses into one.
Inspired by https://github.com/J0nahG/API-Merger - I personally like my API's running on a server NOT a client so i made it a microservice instead of well... a shitty python GUI xD
AI slop generated in 3 seconds btw (it works)


## Quick Start

### Docker (Recommended)

1. Run with Docker:

```bash
docker compose up -d
```

The API will be available at `http://0.0.0.0:5185`

### Manually Build

```bash
go mod tidy
go build -o api-merger .
./api-merger
```

## Configuration

### A note.

I highly reccomend not pointing this to your WAN unless you know exactly what you're doing - I didn't bother to write any auth (+ that would've required mongoDB/some other db to store your key's and thats annoying asf)

### config.json

JSON array of API URLs. Supports both `{{variable}}` and `{variable}` template formats:

```json
{
    "urls": [
        "https://example.com/api?id={{id}}&name={{name}}",
        "https://another.com/api?id={id}"
    ]
}
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `HOST` | `0.0.0.0` | Bind address |
| `PORT` | `5185` | Listen port |
| `CONFIG_PATH` | `config.json` | Path to config file |


## Usage

Configure your Cubelify overlay with:

```
http://YOUR_SERVER_IP:5185/cubelify?id={{id}}&name={{name}}&sources={{sources}}
```

## How It Works

1. Receives request from Cubelify overlay
2. Fetches all configured APIs concurrently
3. Merges scores (additive) and tags (combined)
4. Returns unified response to overlay

### GET /health

I still make health endpoint's like I'm hosting my shit under RatterScanner's health management system zzz

## License

Assumed MIT License. I really don't give a shit.