.PHONY: build clean fmt fmt-check test

build: bin/blogtalk

bin/blogtalk: cmd/blogtalk.go go.mod $(shell find internal -name '*.go' 2>/dev/null)
	@mkdir -p bin
	go build -o bin/blogtalk ./cmd/blogtalk.go

fmt:
	gofmt -w cmd internal

fmt-check:
	test -z "$$(gofmt -l cmd internal)"

test:
	go test ./...

clean:
	rm -f bin/blogtalk
