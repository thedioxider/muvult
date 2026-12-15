.PHONY: all build web dev dev-frontend fmt lint clean

all: fmt lint build

build: web
	go build -o out/muvult ./cmd

web: web/node_modules/.stamp
	cd web && npm run build

web/node_modules/.stamp: web/package.json web/package-lock.json
	cd web && npm ci
	touch $@

dev:
	go run -tags "dev" ./cmd

dev-frontend: web
	go run -tags "dev frontend" ./cmd

fmt: web/node_modules/.stamp
	go fmt ./...
	cd web && npm run format

lint: web
	go vet ./...
	cd web && npm run lint

clean:
	rm -r ./out/ ./web/dist/
