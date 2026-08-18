# Task 3: TCP Listener (Patient Monitor) Report

## Status
**DONE**

## Commits made
- `577865c`: feat(backend): implement TCP listener for patient monitor data ingestion

## Files Created/Modified
- `backend/internal/ingestion/tcp_listener.go`: Created TCPListener and MainEventBus structs, implemented port listening and connection handling.
- `backend/internal/ingestion/tcp_listener_test.go`: Created test suite covering standard data ingestion flow and clean context cancellation.

## Test Summary
All tests pass. 
- `TestTCPListener`: Starts server on a random port, connects, sends data, and verifies parsed canonical output (`models.Numeric` and `models.Waveform`) are correctly pushed to the EventBus channels. Verifies clean shutdown.
- `TestTCPListener_ContextCancellation`: Ensures the listener exits immediately without error when context is canceled prior to/during startup.

## Details & Decisions
- A `net.Listener` is started and accepts connections in a background goroutine to allow the main loop to cleanly monitor `ctx.Done()`.
- Inside `handleConnection`, a local `parser.DummyParser` is instantiated per connection (using the client IP as a dummy Patient/Bed ID) to maintain thread safety over the internal parser RNG, directly addressing the concern from Task 2.
- A `ReadDeadline` approach is used on connection reads. This allows the connection loop to periodically unblock and check if the server has been requested to shut down via context cancellation, preventing ghost connections holding open resources.
- Implemented non-blocking sends to the channel with `default:` fallbacks. This drops data and logs a warning if the Main Event Bus channel is full, ensuring that a slow downstream consumer does not permanently block the ingestion TCP routines.

## Any concerns
None at this time. Standard library usage is optimal and memory considerations (buffer reuse in loop, dropping under high pressure) are handled gracefully.
