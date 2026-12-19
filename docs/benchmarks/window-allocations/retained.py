from pathlib import Path

p = Path("vendor/github.com/cliffom/turbo-graphics/window.go")
s = p.read_text()


def sub(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)


sub(
    "type window struct {",
    """type window struct {
 lastTarget *ebiten.Image
 lastView viewport.View""",
)
sub(
    "ebiten.SetTPS(ebiten.SyncWithFPS)",
    """ebiten.SetTPS(ebiten.SyncWithFPS)
 ebiten.SetScreenClearedEveryFrame(false)""",
)
sub(
    "w.syncFrame(ebiten.NewImageFromImage",
    """if w.frame!=nil && !w.canvas.state.dirty && w.lastTarget==screen && w.lastView==w.view {return}
 w.lastTarget,w.lastView=screen,w.view
 screen.Clear()
 w.syncFrame(ebiten.NewImageFromImage""",
)
p.write_text(s)
