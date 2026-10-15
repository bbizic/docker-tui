.PHONY: build run demo test check fmt clean

build:
	go build -trimpath -o bin/docker-tui ./cmd/docker-tui

run:
	go run ./cmd/docker-tui

demo:
	go run ./cmd/docker-tui --demo

test:
	go test -race ./...

check:
	go vet ./...
	go test ./...
	@test -z "$$(gofmt -l cmd internal)" || (echo 'Run make fmt'; exit 1)

fmt:
	gofmt -w cmd internal

clean:
	rm -rf bin dist coverage.out
