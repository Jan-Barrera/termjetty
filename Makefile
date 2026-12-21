.PHONY: help deps generate dev build run test clean install-wails

WAILS3 ?= $(shell command -v wails3 2>/dev/null || echo $(HOME)/go/bin/wails3)
APP   ?= bin/TermJetty.app
GO    ?= go

help:
	@echo "TermJetty"
	@echo ""
	@echo "  make deps      Install frontend npm dependencies"
	@echo "  make generate  Regenerate Wails JS bindings"
	@echo "  make dev       Run Wails dev mode (hot reload)"
	@echo "  make build     Production macOS app bundle"
	@echo "  make run       Open the built app ($(APP))"
	@echo "  make test      Run Go unit tests"
	@echo "  make clean     Remove build artifacts and frontend dist"
	@echo "  make install-wails  Install Wails v3 CLI via go install"

deps:
	cd frontend && npm install

generate: deps
	$(WAILS3) generate bindings -clean=true -ts

dev: deps
	$(WAILS3) dev -config ./build/config.yml

build: deps
	$(WAILS3) task package

run: build
	open "$(APP)"

test:
	$(GO) test ./...

clean:
	rm -rf bin frontend/dist

install-wails:
	$(GO) install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0