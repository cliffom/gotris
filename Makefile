GO ?= go
GAME := ./cmd/gotris

.PHONY: build clean test bench run

build:
	$(GO) build -o bin/ $(GAME)

clean:
	$(RM) bin/gotris bin/gotris.exe

test:
	$(GO) test ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(GAME)

run:
	$(GO) run $(GAME)
