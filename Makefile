BINARY ?= depscout
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: fmt test build clean scan

fmt:
	gofmt -w cmd internal

test:
	go test ./...

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/depscout

scan: build
	./$(BINARY) scan --dir .

clean:
	rm -f $(BINARY) coverage.out
