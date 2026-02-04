BIN_DIR := bin
BIN := $(BIN_DIR)/homescout

.PHONY: build test install-pi clean

build:
\t@mkdir -p $(BIN_DIR)
\tgo build -o $(BIN) ./cmd/homescout

test:
\tgo test ./...

install-pi: build
\tinstall -d /usr/local/bin
\tinstall -m 0755 $(BIN) /usr/local/bin/homescout

clean:
\trm -rf $(BIN_DIR)
