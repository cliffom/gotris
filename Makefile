GO ?= go
GAME := ./cmd/gotris

.PHONY: build clean test run

build:
	$(GO) build -o bin/ $(GAME)

clean:
	$(RM) bin/gotris bin/gotris.exe

test:
	$(GO) test ./...

run:
	$(GO) run $(GAME)
