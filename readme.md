# Flight Search API

Simple backend service to search flights from multiple providers, combine the results, and return them in a unified format.

---

## What this does

- Fetch flights from multiple providers
- Run requests in parallel (faster response)
- Cache results using Redis
- Retry failed providers in the background
- Support sorting & filtering
- Return consistent response format
- Handle errors with traceable error IDs

---

## Tech stack

- Go
- Fiber
- Redis

---

## How it works (high level)

Request flow:
- **handler**: handle HTTP request/response
- **service**: filtering + sorting logic
- **aggregator**: call providers, handle cache, retry failed ones
- **provider**: simulate external APIs (mock data)
- **mapper**: normalize different provider formats into one

---

## Prerequisites

Make sure you have the following installed:

- **Go** (>= 1.22)
- **Redis** (running on `localhost:6379`)

### Install Redis (WSL / Ubuntu)

```bash
sudo apt update
sudo apt install redis-server -y
sudo service redis-server start
```

### macOS (using Homebrew):

```bash
brew install redis
brew services start redis
```

### Verify Redis
```bash
redis-cli ping
```
Expected: 
```bash
PONG
```

If you use another OS, please install Redis using your system’s package manager.

---

## Setup

### 1. Clone
- git clone
- cd flight-search
### 2. Install dependencies
- go mod tidy
### 3. Create `.env`
- setup .env use env_example file
### 4. Run
- go run main.go


---

## API

### GET `/flights`

### Required params

- `origin` (string)
- `destination` (string)
- `departure_date` (YYYY-MM-DD)

### Optional params

- `min_price` (int)
- `max_price` (int)
- `stops` (int)
- `arrival_date` (YYYY-MM-DD)
- `max_duration` (int) (in minutes)
- `sort_by` → price | duration | departure_time | arrival_time | score (price + duration + stops)
- `order` → asc | desc
- `cabin_class` (string) → economy | business | first
- `airlines` (string) → airasia | garuda | batikair | lionair

---

## Sorting

If using `score`, flights are ranked based on total score calculation:

- Price (60%)
- Duration (30%)
- Stops (10%)

The scoring weights are defined in code and can be easily tuned.
---

## Caching

- Uses Redis
- Cache key: `origin-destination-date`
- TTL configurable via env (`FLIGHTS_CACHE_TTL`)
- Cache also stores which providers failed

---

## Retry mechanism

If a provider fails:
- It gets retried in background
- Max 3 attempts
- With exponential backoff (1s → 2s → 4s)

If retry succeeds:
- Cache gets updated

---

## Error response

API returns errors in a consistent JSON format with a unique `error_id` for tracing.

- Clients can specify the language using the `Accept-Language` header.
- Default language: `id` (Indonesian)
- Supported languages: `id`, `en`

Example Indonesian:

```json
{
  "error": "min_price harus berupa angka",
  "error_id": "iZZGCYcmy"
}
```

## Technical Notes

- Clean separation of concerns: handler → service → aggregator → provider → mapper
- Providers are called concurrently using goroutines
- Each provider call is bounded by a configurable timeout (default: 2s)
- Redis is used for caching with configurable TTL
- Failed providers are retried asynchronously with exponential backoff
- Error handling is centralized with unique error IDs for tracing

## Technical Highlights

- Concurrent provider calls using goroutines and channels
- Cache-first strategy with Redis
- Background retry mechanism for failed providers
- Unified response mapping across different provider formats
- Configurable via environment variables