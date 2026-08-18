# ICU Central Monitor Aggregator

## Overview
ICU Central Monitor Aggregator is an advanced, real-time central monitoring system built specifically for Intensive Care Units (ICU). It is an evolution of the OTRIS (Operating Theater Real-time Integration System) architecture, shifting the focus from single-room surgical integration to multi-bed continuous monitoring.

## Features
- **Multi-Protocol Ingestion:** Supports legacy TCP HL7 MLLP (Patient Monitors) and modern MQTT (Ventilators / IoT Gateways).
- **High Performance Backend:** Built with Go (Golang) utilizing Goroutines for handling massive concurrent I/O operations without bottlenecks.
- **Persistent Data:** Uses PostgreSQL and TimescaleDB for efficient storage and retrieval of time-series telemetry data.
- **Real-time Web Dashboard:** React + Vite frontend using Zustand for state management and WebSockets for sub-second data rendering without UI lag.
- **Remote Access (Online):** Designed with hybrid connectivity, allowing secure local network usage and safe remote access via Cloudflare Tunnels and Cloud MQTT bridging.

## Documentation
Please refer to the `docs/` folder for detailed architectural specifications and implementation plans.
- **Master Architecture:** `docs/architecture/master-architecture-icu.md`
- **Design Spec:** `docs/superpowers/specs/2026-08-18-icu-aggregator-design.md`
- **Implementation Plan:** `docs/superpowers/plans/2026-08-18-icu-aggregator-plan.md`

## Setup
*(Implementation is planned. Check the plan document to begin development).*
