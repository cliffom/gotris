GO ?= go
GAME := ./cmd/gotris
BENCH = $(GO) test -run '^$$' -bench . -benchmem $(GAME)

.PHONY: build clean test refresh update-render-hashes demo bench bench-all bench-compare run

build:
	$(GO) build -o bin/ $(GAME)

clean:
	$(RM) bin/gotris bin/gotris.exe

test:
	$(GO) test ./...

refresh: demo update-render-hashes

update-render-hashes:
	$(GO) test -count=1 -run '^TestRenderHashes$$' $(GAME) -args -update-render-hashes

demo:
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
