# Yuktee Lead Engine (Part B)

This is a simplified, event-driven Go backend that simulates a conversation revenue system handling asynchronous signals from multiple sources.

## Requirements
- Go 1.21+
- PostgreSQL
- Redis

## Setup

1. Copy `.env.example` to `.env` and configure your database/redis credentials.
   ```sh
   cp .env.example .env
   ```

2. Download dependencies:
   ```sh
   go mod tidy
   ```

3. Run the application:
   ```sh
   go run cmd/main.go
   ```
   The application will automatically migrate the database tables (`leads`, `signals`, `state_transitions`) on startup.

## Testing

Run tests with the race detector enabled:
```sh
go test ./tests/... -v -race
```

## API Usage

### 1. Ingest a Lead
```sh
curl -X POST http://localhost:8080/leads \
  -H 'Content-Type: application/json' \
  -d '{"name":"Jane Doe","phone":"+919876543210","source":"website"}'
```
Response:
```json
{
  "id": "a1b2c3d4-e5f6-7890-1234-56789abcdef0",
  "message": "Lead ingested, signals being collected"
}
```

### 2. View Lead State and History
Wait a few seconds for signals to be simulated, then check the lead state:
```sh
curl http://localhost:8080/leads/a1b2c3d4-e5f6-7890-1234-56789abcdef0
```

## Architecture Notes

### Concurrency
Signals are generated asynchronously using goroutines and sent via a buffered Go channel to a single listener/processor. This guarantees they are processed one by one as they arrive, removing database-level race conditions.

### Redis Race-Condition Lock
When Voice and WhatsApp signals arrive, they compete for a Redis distributed lock (`SET NX EX`). The winner is processed normally. The loser is still stored in the database for auditing but marked as `superseded` and ignored by the decision engine.

### Data Model
- **`leads`**: Contains `intent` and `action` (current state).
- **`signals`**: Stores all incoming signals, including superseded ones.
- **`state_transitions`**: An immutable audit log tracking every time the decision engine changed the lead's action based on a new signal.

### Business Assumption: `answered + Low intent`
In the decision engine, a Voice outcome of `answered` combined with `Low` intent evaluates to `retry_whatsapp` rather than `assign_to_sales`. 
**Rationale**: Answering the phone does not mean a prospect is sales-ready. If the intent scorer evaluates them as `Low` intent based on the conversation, sending them to a human sales rep is a waste of rep time. They should be nurtured via WhatsApp first. This is a deliberate tradeoff designed to protect sales rep bandwidth.
