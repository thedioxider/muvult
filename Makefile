.PHONY: all build web integrations/streamrip dev dev-frontend fmt lint clean

all: fmt lint build

build: web integrations/streamrip
	go build -o out/muvult ./cmd

web: web/node_modules/.stamp
	cd web && npm run build

web/node_modules/.stamp: web/package.json web/package-lock.json
	cd web && npm ci
	touch $@

integrations/streamrip: integrations/streamrip/.venv/.stamp
	cd integrations/streamrip && uv run pyinstaller --clean --noconfirm muvult-streamrip.spec

integrations/streamrip/.venv/.stamp: integrations/streamrip/pyproject.toml integrations/streamrip/uv.lock
	cd integrations/streamrip && uv sync --locked

dev: integrations/streamrip
	go run -tags "dev" ./cmd

dev-frontend: integrations/streamrip web
	go run -tags "dev frontend" ./cmd

fmt: integrations/streamrip/.venv/.stamp web/node_modules/.stamp
	go mod tidy
	go fmt ./...
	cd integrations/streamrip && uv run ruff format
	cd web && npm run format

lint: integrations/streamrip/.venv/.stamp web/node_modules/.stamp
	go vet ./...
	cd integrations/streamrip && uv run ruff check
	cd web && npm run lint

clean:
	rm -r ./out/ ./web/dist/ ./integrations/streamrip/build/ ./integrations/streamrip/dist/
