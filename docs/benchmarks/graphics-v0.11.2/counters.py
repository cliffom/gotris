"""Count window callbacks separately from submissions on both releases."""

from pathlib import Path

window = Path("vendor/github.com/cliffom/turbo-graphics/window.go")
code = window.read_text()
# In v0.11.2 syncFrame runs inside submit, after the clean-frame early return.
# The old probe counted calls to syncFrame as draws. Move that counter to Draw.
assert code.count("ProbeDraws++") == 1
code = code.replace("ProbeDraws++", "ProbeSubmits++")
anchor = "func (w *window) Draw(screen *ebiten.Image) {"
assert code.count(anchor) == 1
window.write_text(
    code.replace(anchor, anchor + "\nProbeDraws++") + "\nvar ProbeSubmits int\n"
)

probe = Path("docs/benchmarks/window-allocations/probe.go.txt").read_text()
probe = probe.replace("updates, draws, uploads", "updates, draws, submits, uploads")
probe = probe.replace("s.vsync =", "s.submits = graphics.ProbeSubmits\n s.vsync =")
probe = probe.replace("draws=%d uploads=", "draws=%d submits=%d uploads=")
probe = probe.replace("b.draws-a.draws,", "b.draws-a.draws, b.submits-a.submits,")
Path("cmd/gotris/probe_test.go").write_text(probe)
