# Makefile for Chapa IA

GO_BIN=chapa-server
PYTHON_VENV=.venv
PYTHON=$(PYTHON_VENV)/bin/python
PIP=$(PYTHON_VENV)/bin/pip

.PHONY: all setup build run-bridge run-ingestor test-integration clean

all: setup build

setup:
	@echo "📦 Setting up environment..."
	mkdir -p data config web
	[ -d $(PYTHON_VENV) ] || python3 -m venv $(PYTHON_VENV)
	$(PIP) install -r engine/requirements.txt

build:
	@echo "💪 Building Go Ingestor..."
	go build -o $(GO_BIN) ./cmd/chapa-server/main.go

run-bridge:
	@echo "🧠 Starting Python Brain..."
	$(PYTHON) engine/bridge/main.py

run-ingestor: build
	@echo "💪 Starting Go Ingestor..."
	./$(GO_BIN)

test-integration: build
	@echo "🚀 Running integration test..."
	./scripts/test_integration.sh

clean:
	rm -f $(GO_BIN)
	rm -rf $(PYTHON_VENV)
