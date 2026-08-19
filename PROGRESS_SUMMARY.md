# Progress Update - Milestone 2.5 (Part 1)

1. Modified `backend/internal/parser/engine.go` to introduce the universal `ParseResult` struct containing `Numerics` and `Waveforms`.
2. Updated the `Parser` interface and `DummyParser` implementation to return `ParseResult`.
3. Created `backend/internal/parser/mdc_mapper.go` with exact match dictionary based on IEEE 11073 standard MDC codes and a fallback substring mapper. No HL7 library used.
4. Created `backend/internal/parser/mdc_mapper_test.go` to cover the logic and test substring variations.
5. Adapted `backend/internal/ingestion/tcp_listener.go` and `backend/internal/ingestion/mqtt_subscriber.go` to correctly consume the updated `ParseResult`.
6. Adjusted `backend/internal/parser/engine_test.go` to verify the modified `DummyParser`.
7. All tests run perfectly and code is committed to branch `main`.
8. Refactored `mdc_mapper.go` to use the standard library `strings.Contains` for improved readability.

# Progress Update - Milestone 2.5 (Part 2)

9. Implemented `backend/internal/parser/pragmatic_hl7.go` representing the pragmatic, regex/string-based HL7 parser logic. It successfully handles CR/LF variability and irregular OBX segments.
10. Leveraged the newly minted `MDCMapper` in the parse loop to accurately convert known raw MDC strings to canonical names.
11. Created `backend/internal/parser/pragmatic_hl7_test.go` and confirmed proper parsing of both waveforms and numerics, as well as correct fallback ID extraction when primary headers (PID/PV1) are missing.
12. Modified `backend/internal/ingestion/tcp_listener.go` to instantiate and use `PragmaticHL7Parser` using the connection IP as a fallback identifier instead of `DummyParser`.
13. Updated test payloads in `backend/internal/ingestion/tcp_listener_test.go` so they represent realistic HL7 string blocks rather than the arbitrary "dummy raw data" text used previously.

# Progress Update - Milestone 3 (Part 1)

14. Created `frontend/src/types/canonical.ts` establishing strict TypeScript interfaces (`MedicalEvent`, `NumericData`, `WaveformData`) reflecting the backend canonical structure.
15. Implemented `frontend/src/composables/useWebsocket.ts` wrapping native browser WebSocket with an auto-reconnect strategy (3 seconds backoff timeout) to handle backend restarts seamlessly.
16. Added `frontend/src/stores/vitalsStore.ts` using Pinia Setup Store. It manages incoming JSON payloads, updates `NumericData` indexed by `bed_id`, and explicitly bypasses `WaveformData` to avoid unnecessary Vue reactivity overheads on large arrays.

# Progress Update - Milestone 3 (Part 2)

17. Implemented `frontend/src/components/WaveformCanvas.vue` using native HTML5 Canvas and `requestAnimationFrame` for high-performance rendering.
18. Implemented a realistic sweep/erase bar algorithm handling data from custom DOM events, buffered safely using bounded arrays to reduce GC.
19. Created `frontend/src/components/BedMonitorCard.vue` as a highly modular card supporting grid layouts, mapping directly to specific `bedId` props via the Pinia store.
20. Integrated everything in `frontend/src/views/DashboardView.vue` as a solid Proof of Concept display targeting the TCP fallback bed ID.

# Progress Update - Milestone 3 (Refinement)

21. Refactored layout in `frontend/src/components/BedMonitorCard.vue`. Implemented CSS Grid for the primary card container and Flex column with `min-height: 0` for waveforms, entirely eliminating clipping and overflow issues.
22. Applied a dark digital ICU aesthetic. Used `Roboto Mono`/`Courier New` fonts, increased numeric metric size significantly, removed unnecessary padded borders, and added neon-style `text-shadow` bloom effects referencing `currentColor`.
23. Updated `frontend/src/components/WaveformCanvas.vue` to use `ResizeObserver`. This actively synchronizes the internal `canvas.width` and `canvas.height` with its DOM client dimensions, ensuring the drawing engine remains perfectly sharp on fluid window resizing.

# Progress Update - Milestone 3 (Design Polish)

24. Refined styling in `frontend/src/components/BedMonitorCard.vue` to achieve a flat, clean, and solid aesthetic typical of high-end clinical monitors (e.g., Mindray).
25. Completely stripped out glowing `text-shadow` effects, replacing them with stark, sharp, contrasting colors against a pure `#000` background.
26. Unified typography under bold monospace with `-webkit-font-smoothing: antialiased` for maximum legibility. Removed redundant nested borders, retaining only a single structural divider.
