.PHONY: all build generate web integrations/streamrip dev dev-frontend tidy fmt lint clean

MAIN_PACKAGE := ./cmd/muvult

all: fmt lint build

build: deps generate web integrations/streamrip
	go build -o out/muvult $(MAIN_PACKAGE)

deps:
	go mod download

generate: deps
	go generate ./...

web: web/node_modules/.stamp
	cd web && npm run build

web/node_modules/.stamp: web/package.json web/package-lock.json
	cd web && npm ci
	touch $@

integrations/streamrip: integrations/streamrip/dist/muvult-streamrip

integrations/streamrip/dist/muvult-streamrip: \
		integrations/streamrip/.venv/.stamp \
		integrations/streamrip/muvult-streamrip.spec \
		$(shell find integrations/streamrip/src -type f -name '*.py')
	cd integrations/streamrip && uv run pyinstaller --clean --noconfirm muvult-streamrip.spec

integrations/streamrip/.venv/.stamp: integrations/streamrip/pyproject.toml integrations/streamrip/uv.lock
	cd integrations/streamrip && uv sync --locked
	touch $@

dev: deps generate integrations/streamrip
	go run -tags "dev" $(MAIN_PACKAGE)

dev-frontend: deps generate integrations/streamrip web
	go run -tags "dev frontend" $(MAIN_PACKAGE)

tidy: deps fmt lint

fmt: deps generate integrations/streamrip/.venv/.stamp web/node_modules/.stamp
	go mod tidy
	go fmt ./...
	cd integrations/streamrip && uv run ruff format
	cd web && npm run format

lint: deps generate integrations/streamrip/.venv/.stamp web/node_modules/.stamp
	go vet ./...
	cd integrations/streamrip && uv run ruff check
	cd web && npm run lint

clean:
	rm -r ./internal/database/sqlite/generated/ ./out/ ./web/dist/ ./integrations/streamrip/build/ ./integrations/streamrip/dist/
