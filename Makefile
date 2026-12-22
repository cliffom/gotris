GO ?= go
GAME := ./cmd/gotris
RENDER_TEST = $(GO) test -count=1 -run '^TestRenderHashes$$' $(GAME)
BENCH = $(GO) test -run '^$$' -bench . -benchmem $(GAME)

.PHONY: help
help: ## List available targets and what they do (default)
	@awk -F ':.*## ' '\
		/^## / { printf "\n%s\n", substr($$0, 4) } \
		/^[[:alnum:]_-]+:.*## / { printf "make %-21s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

## Build and run
.PHONY: build run versus cpu clean

build: ## Build Gotris in bin/
	$(GO) build -o bin/ $(GAME)

run: ## Launch Gotris from source
	$(GO) run $(GAME)

versus: ## Launch a local two-player match
	$(GO) run $(GAME) -versus

cpu: ## Play against the computer
	$(GO) run $(GAME) -cpu

clean: ## Remove Gotris binaries from bin/
	$(RM) bin/gotris bin/gotris.exe

## Checks
.PHONY: check test check-render-hashes

check: test ## Run tests, check formatting and modules, and run vet
	@files=$$(gofmt -l cmd) || exit 1; \
	if [ -n "$$files" ]; then \
		printf 'Run go fmt ./... to format these files\n%s\n' "$$files" >&2; \
		exit 1; \
	fi
	$(GO) mod tidy -diff
	$(GO) vet ./...

test: ## Run all Go tests
	$(GO) test ./...
	cd third_party/turbo-graphics && $(GO) test ./...

check-render-hashes: ## Compare rendered frames with the saved hashes
	$(RENDER_TEST)

## Refresh visual assets
.PHONY: refresh update-render-hashes demo

refresh: demo update-render-hashes ## Regenerate hashes and both demos (requires FFmpeg)

update-render-hashes: ## Regenerate the visual regression hashes
	$(RENDER_TEST) -args -update-render-hashes

demo: ## Regenerate the gameplay GIF and MP4 (requires FFmpeg)
	@set -eu; \
	command -v ffmpeg >/dev/null || { echo "make demo requires FFmpeg" >&2; exit 1; }; \
	mkdir -p docs/images docs/videos; \
	dir=$$(mktemp -d "$$PWD/docs/.demo.XXXXXXXX"); \
	trap '$(RM) "$$dir"/*; rmdir "$$dir"' EXIT; \
	$(GO) test -count=1 -run '^TestGameplayDemo$$' $(GAME) -args -demo-dir="$$dir"; \
	ffmpeg -v error -i "$$dir/frames.mkv" -vf fps=30,palettegen -frames:v 1 "$$dir/palette.png"; \
	ffmpeg -v error -i "$$dir/frames.mkv" -i "$$dir/palette.png" \
		-lavfi 'fps=30[x];[x][1:v]paletteuse=dither=none' -loop 0 "$$dir/demo.gif"; \
	ffmpeg -v error -i "$$dir/frames.mkv" -i "$$dir/audio.m4a" \
		-c:v libx264 -tune animation -crf 12 -vf 'scale=out_color_matrix=bt709:flags=accurate_rnd+full_chroma_int,format=yuv420p' \
		-colorspace bt709 -c:a copy -movflags +faststart "$$dir/demo.mp4"; \
	mv "$$dir/demo.gif" docs/images/gotris-gameplay.gif; \
	mv "$$dir/demo.mp4" docs/videos/gotris-gameplay.mp4

## Benchmarks
.PHONY: bench bench-all bench-compare

bench: ## Run offscreen benchmarks with allocation stats
	$(BENCH)

bench-all: SHELL := /bin/bash
bench-all: ## Run all benchmarks and save results (needs display)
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

bench-compare: ## Compare the last two saved bench-all runs
	@$(GO) run ./cmd/benchcompare
