.PHONY: build test install-pi clean

build:
	go build -o bin/homescout ./cmd/homescout

test:
	go test ./...

# Install to /usr/local/bin. Run "make build" as your user first (so Go is in PATH), then "sudo make install-pi".
install-pi:
	install -m 0755 bin/homescout /usr/local/bin/homescout

clean:
	rm -rf bin
