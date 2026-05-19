.PHONY: build clean

build: bin/blogtalk

bin/blogtalk: cmd/blogtalk.go go.mod
	@mkdir -p bin
	go build -o bin/blogtalk ./cmd/blogtalk.go

clean:
	rm -f bin/blogtalk
