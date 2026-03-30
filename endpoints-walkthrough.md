# Backend REST API — Walkthrough

## What was done

Transformed the Go backend from a CLI test script into a full HTTP REST API server.

### New Files
| File | Purpose |
|------|---------|
| [handler/middleware.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/handler/middleware.go) | CORS + JSON content-type middleware |
| [handler/flight_handler.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/handler/flight_handler.go) | `GET /api/flights`, `GET /api/flights/search` |
| [handler/purchase_handler.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/handler/purchase_handler.go) | `POST /api/purchases` |

### Modified Files
| File | Changes |
|------|---------|
| [model/flight.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/model/flight.go) | Added JSON tags to `Flight`, `User`, `Purchase` |
| [service/flight_service.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/service/flight_service.go) | Added `NewFlightService()` constructor, `GetAvailableFlights()` (filters seats > 0) |
| [service/purchase_service.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/service/purchase_service.go) | Added `NewPurchaseService()` constructor, fixed `CreatePurchase` to decrement seats |
| [repository/sqlite/flight.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/repository/sqlite/flight.go) | Fixed search query: `DATE()` instead of `CAST(x AS DATE)` |
| [main.go](file:///d:/Code/Anul2-2/MPP/flight-management/backend/main.go) | Complete rewrite: HTTP server, DB schema init, seed data (6 flights) |

### API Endpoints
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/flights` | All flights with available seats > 0 |
| `GET` | `/api/flights/search?destination=X&date=YYYY-MM-DD` | Search by destination + date |
| `POST` | `/api/purchases` | Buy tickets — decrements seats atomically |

### Key Bug Fixes
- `CreatePurchase` was checking seat availability but **not decrementing** seats — now fixed
- SQLite search query used `CAST(x AS DATE)` which doesn't work — changed to `DATE()`

## Testing

All 3 endpoints verified with curl:
- ✅ `GET /api/flights` — returns 6 seeded flights
- ✅ `GET /api/flights/search` — correctly filters by destination and date
- ✅ `POST /api/purchases` — creates purchase and decrements seats (150 → 148 after buying 2)
- ✅ Build: `go build ./...` — no errors

## How to Run
```bash
cd backend
go run .
# Server starts on http://localhost:8080
```
