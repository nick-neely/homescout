.PHONY: build test install-pi clean

build:
	go build -o bin/homescout ./cmd/homescout

test:
	go test ./...

install-pi: build
	install -m 0755 bin/homescout /usr/local/bin/homescout

clean:
	rm -rf bin
