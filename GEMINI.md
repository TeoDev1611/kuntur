# GEMINI.md - Chapa IA Project Context

This file provides the current technical context and roadmap for the AI Agent.

## 👮‍♂️ Project Overview
**Chapa IA** is a local-first surveillance system for Ecuador. It separates the "Muscles" (Go) from the "Eyes" (Python) using a ZeroMQ bridge for high-performance frame processing.

## 🛠️ Current Tech Stack & Integration
- **ZMQ Bridge:** PUSH/PULL pattern on `tcp://localhost:5555`.
- **Go Side:** `pkg/stream` handles `RingBuffer` (100 frames) and RTSP capture via `aler9/gortsplib@v1.0.1`.
- **Python Side:** `engine/bridge/main.py` receives raw bytes and monitors throughput (FPS).
- **Frontend:** Material Design 3 (M3) UI served at `:8080`.

## 📊 Phase Roadmap & Progress

### ✅ Phase 0 & 1 (Infrastructure)
- [x] Initial structure and ZMQ boilerplate.
- [x] High-performance Ring Buffer in Go.
- [x] Raw bytes transfer (Go -> Python) verified at ~30 FPS.
- [x] Stabilized Go dependencies (`gortsplib` + `x/net`).

### ✅ Phase 1.5 (Management & UI)
- [x] **Material Design 3** Web Interface.
- [x] Dynamic Camera Management (Add/List/Status).
- [x] Simulated RTSP connection health-checks.

### 🚧 Phase 2 (AI Brain) - NEXT
- [ ] Install and configure `ultralytics` in the Python venv.
- [ ] Load YOLOv10 weights in `engine/core`.
- [ ] Convert ZMQ byte stream to OpenCV images in Python.
- [ ] Implement first detection logic (Motorcycles/People).

## 📝 Technical Notes
- **Development:** Use `make setup` for initial environment prep.
- **Testing:** Use `./scripts/test_integration.sh` to verify the bridge.
- **UI:** The frontend uses Material Web Components via CDN for a modern look without heavy build steps.