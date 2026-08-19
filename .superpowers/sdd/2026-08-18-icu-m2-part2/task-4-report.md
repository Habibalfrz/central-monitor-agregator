## Task 4: MQTT Subscriber (Ventilator) - Execution Report

**Status:** DONE

**Commits Made:**
- `0925a8a feat: add MQTT subscriber for ventilators`

**Test Summary:**
- Added basic tests for `MQTTSubscriber` initialization and start cancellation behavior.
- Run `go test ./internal/ingestion/...` which passed successfully.

**Concerns / Notes:**
- To properly test `MQTTSubscriber.Start` without failing on connection, a mock for `mqtt.Client` or an integration test using a local broker (like Mosquitto via Docker/Testcontainers) would be ideal. I added a basic failure test to ensure it handles connection errors.
- The `handleMessage` creates a new `DummyParser` per message. This mimics the isolation done in `TCPListener`, avoiding concurrent usage of `rand.Rand` within the parser. In a real application, the Parser logic might be stateless or managed differently.
- Added `github.com/eclipse/paho.mqtt.golang` dependency to the project.
