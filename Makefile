# Makefile para KUNTUR - Vigilancia Inteligente

GO_BIN=kuntur-server
PYTHON_VENV=.venv
PYTHON=$(PYTHON_VENV)/bin/python
PIP=$(PYTHON_VENV)/bin/pip

.PHONY: all setup build run-bridge run-ingestor clean

all: setup build

setup:
	@echo "🦅 Configurando KUNTUR..."
	mkdir -p data/captures config web
	[ -d $(PYTHON_VENV) ] || python3 -m venv $(PYTHON_VENV)
	$(PIP) install ultralytics opencv-python numpy zmq

build:
	@echo "💪 Compilando Ingestor Go..."
	go build -o $(GO_BIN) ./cmd/chapa-server/main.go

run-bridge:
	@echo "🦅 Iniciando Cerebro KUNTUR (Python)..."
	$(PYTHON) engine/bridge/main.py

run-ingestor: build
	@echo "💪 Iniciando Ingestor KUNTUR (Go)..."
	./$(GO_BIN)

clean:
	rm -f $(GO_BIN)
	rm -rf data/captures/*