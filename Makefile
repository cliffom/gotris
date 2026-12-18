GO ?= go
GAME := ./cmd/gotris

.PHONY: build clean test bench bench-all run

build:
	$(GO) build -o bin/ $(GAME)

clean:
	$(RM) bin/gotris bin/gotris.exe

test:
	$(GO) test ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(GAME)

bench-all: bench
	@set -eu; \
	dir=$$(mktemp -d); \
	trap '$(RM) "$$dir/gotris.test"; rmdir "$$dir"' EXIT; \
	$(GO) test -c -o "$$dir/gotris.test" $(GAME); \
	for mode in soak paced uncapped native; do \
		printf '\n== %s ==\n' "$$mode"; \
		GOTRIS_PERF="$$mode" "$$dir/gotris.test"; \
	done

run:
	$(GO) run $(GAME)
