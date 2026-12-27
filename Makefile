BIN ?= bin/precis
WEB := web

.PHONY: check build dev test web-install web-check build-darwin-arm64 fmt

web-install:
	cd $(WEB) && npm ci

web-check: web-install
	cd $(WEB) && npx tsc --noEmit
	cd $(WEB) && npm run lint
	cd $(WEB) && npm test
	cd $(WEB) && npm run build

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './web/*')

check: web-check
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './web/*'))" || (echo "gofmt needed:" && gofmt -l $$(find . -name '*.go' -not -path './web/*') && exit 1)
	go vet ./cmd/... ./internal/...
	go test -race ./cmd/... ./internal/...
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/precis

build: web-check
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/precis

dev: web-install
	cd $(WEB) && npm run build
	go run ./cmd/precis review --no-open

test:
	go test -race ./cmd/... ./internal/...
	cd $(WEB) && npm test

build-darwin-arm64: web-install
	cd $(WEB) && npm run build
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o bin/precis-darwin-arm64 ./cmd/precis
