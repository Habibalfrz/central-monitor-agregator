---
name: project-icu-aggregator-architecture
description: High-level overview of the ICU Central Monitor Aggregator architecture, transitioning from OTRIS to Go and PostgreSQL.
metadata:
  type: project
---
We are building the ICU Central Monitor Aggregator, evolving from the previous OTRIS project. 

The new system handles multi-bed telemetry (Patient Monitors, Ventilators) continuously.
The key architectural shifts are:
1. **Backend:** Golang instead of Node.js for high-concurrency (Goroutines) and memory efficiency to handle thousands of connections.
2. **Database:** PostgreSQL + TimescaleDB for persistent time-series telemetry data (OTRIS was solely in-memory).
3. **Data Ingestion:** Supports TCP (HL7 MLLP) and MQTT (via IoT Gateways) for diverse medical device support.
4. **Online Capabilities:** Hybrid setup supporting Cloudflare Tunnels for secure web access and Cloud MQTT for mobile app alerts.
5. **Frontend:** React + Vite + Zustand + TailwindCSS v4 focusing on a Multi-Bed Grid Layout.

**Why:** To support continuous, scalable, persistent 24/7 monitoring across an entire ICU ward with remote access capabilities.
**How to apply:** When implementing features, reference the Golang/Go concurrency patterns, use TimescaleDB for telemetry persistence, and ensure the frontend maintains high performance via WebSockets and Zustand.
