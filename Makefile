GO ?= go
GAME := ./cmd/gotris
BENCH = $(GO) test -run '^$$' -bench . -benchmem $(GAME)

.PHONY: build clean test bench bench-all bench-compare run

build:
	$(GO) build -o bin/ $(GAME)

clean:
	$(RM) bin/gotris bin/gotris.exe

test:
	$(GO) test ./...

bench:
	$(BENCH)

bench-all: SHELL := /bin/bash
bench-all:
	@set -euo pipefail; \
	mkdir -p benchmark-results; \
	stamp=$$(date -u +%Y-%m-%dT%H%M%SZ); \
	log="benchmark-results/$$stamp-$$$$.txt"; \
	dir=$$(mktemp -d); \
	trap '$(RM) "$$dir/gotris.test"; rmdir "$$dir"' EXIT; \
	( \
		echo "Gotris benchmark run: $$stamp"; \
		echo "Revision: $$(git describe --always --dirty 2>/dev/null || echo unknown)"; \
		$(GO) version; \
		printf '\n== bench ==\n'; \
		$(BENCH); \
		$(GO) test -c -o "$$dir/gotris.test" $(GAME); \
		for mode in soak paced uncapped native fixed; do \
			printf '\n== %s ==\n' "$$mode"; \
			GOTRIS_PERF="$$mode" "$$dir/gotris.test"; \
		done; \
	) 2>&1 | tee "$$log.partial"; \
	mv "$$log.partial" "$$log"; \
	echo "Saved results to $$log"

bench-compare:
	@$(GO) run ./cmd/benchcompare

run:
	$(GO) run $(GAME)
