BINARY := bin/platform

.PHONY: test lint build install example smoke clean

test:
	go test -race -count=1 ./...

lint:
	test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './.git/*'))"
	go vet ./...

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/platform

install:
	go install ./cmd/platform

example: build
	mkdir -p dist
	@set -e; out=$$(mktemp -d dist/notifications.XXXXXX); \
		$(BINARY) create service notifications --module example.com/acme/notifications --output-dir "$$out"; \
		echo "Generated example: $$out"

smoke: build
	./scripts/demo.sh

clean:
	rm -rf bin dist
