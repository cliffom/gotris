from pathlib import Path

p = Path("cmd/gotris/performance_test.go")
anchor = "switch mode := os.Getenv(perfEnv); mode {"
s = p.read_text()
assert s.count(anchor) == 1
p.write_text(s.replace(anchor, anchor + '\ncase "display": runDisplayProbe()'))
p = Path("vendor/github.com/cliffom/turbo-graphics/window.go")
s = p.read_text()
anchor = "raw.Pad = w.pad.read(w.loop.Connected())"
assert s.count(anchor) == 1
s = s.replace(
    anchor,
    anchor
    + """
            if ProbePad!=nil {
                raw.Pad=animation.PadSample{Connected:true,Down:animation.Buttons(ProbePad(raw.Pad.Connected))}
            }""",
)
s = s.replace(
    "func (w *window) Draw(screen *ebiten.Image) {",
    "func (w *window) Draw(screen *ebiten.Image) {\nProbeDraws++",
)
s = s.replace(
    "screen.DrawImage(w.frame, &op)",
    """screen.DrawImage(w.frame, &op)
ProbeSubmits++
if ProbePending { ProbePending=false }""",
)
s = s.replace(
    "upload(w.frame, w.canvas.pixels.Pix)",
    "ProbeUploads++\nupload(w.frame, w.canvas.pixels.Pix)",
)
p.write_text(
    s
    + "\nvar ProbePad func(bool)uint32\nvar ProbeDraws, ProbeSubmits, ProbeUploads int\nvar ProbePending bool\n"
)
source = Path("docs/benchmarks/controller/prepare_display.py").read_text()
observer = source[source.index("metal = root /") :]
root = Path(".")
exec(observer)
