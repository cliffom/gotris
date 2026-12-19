from pathlib import Path

p = Path("vendor/github.com/cliffom/turbo-graphics/window.go")
s = p.read_text()
a = "if w.frame != nil && !w.canvas.state.dirty && w.lastTarget == screen && w.lastView == w.view {\n\t\treturn\n\t}"
assert s.count(a) == 1
s = s.replace("type window struct {", "type window struct {\n idleDraws int")
s = s.replace(
    a,
    """if w.frame != nil && !w.canvas.state.dirty && w.lastTarget == screen && w.lastView == w.view && w.idleDraws < 3 {
 w.idleDraws++
 return
}
w.idleDraws=0""",
)
p.write_text(s)
