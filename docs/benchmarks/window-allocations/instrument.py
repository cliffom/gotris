from pathlib import Path

p = Path("vendor/github.com/cliffom/turbo-graphics/window.go")
s = p.read_text()


def sub(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)


sub(
    "func (w *window) Update() error {",
    "var ProbeUpdates,ProbeDraws,ProbeUploads,ProbePads int\nfunc (w *window) Update() error {\nProbeUpdates++",
)
sub(
    "raw.Pad = w.pad.read(w.loop.Connected())",
    "raw.Pad = w.pad.read(w.loop.Connected()); if raw.Pad.Connected { ProbePads++ }",
)
sub(
    "w.syncFrame(ebiten.NewImageFromImage",
    "ProbeDraws++\nw.syncFrame(ebiten.NewImageFromImage",
)
sub(
    "upload(w.frame, w.canvas.pixels.Pix)",
    "ProbeUploads++\nupload(w.frame, w.canvas.pixels.Pix)",
)
p.write_text(s)
p = Path("cmd/gotris/performance_test.go")
s = p.read_text()
sub("options.MaxFPS = maxFPS", "options.MaxFPS = probeFPS")
sub("memory(0)\n\t\t}", "probeBoundary(0)\n\t\t}")
sub("memory(frames)", "probeBoundary(1)")
sub('fmt.Printf("frames=%d redraws=', 'probeReport()\nfmt.Printf("frames=%d redraws=')
p.write_text(s)
