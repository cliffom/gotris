"""Attach a presented-time observer to both Metal paths in a vendored test copy."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
(root / 'display.go').write_bytes(Path(__file__).with_name('display.go.txt').read_bytes())
perf = root / 'performance_test.go'
switch = 'switch mode := os.Getenv(perfEnv); mode {'
perf.write_text(perf.read_text().replace(switch, switch + '\ncase "display": runDisplayProbe()'))
metal = root / 'vendor/github.com/hajimehoshi/ebiten/v2/internal/graphicsdriver/metal/view_macos.go'
code = metal.read_text().replace('"time"', '"time"\n "fmt"\n "sync"')
signature = 'cb mtl.CommandBuffer, d ca.MetalDrawable) {'
assert code.count(signature) == 2
code = code.replace(signature, signature + '\n observePresentation(d)')
metal.write_text(code + r"""
var observer objc.Block
var submitted sync.Map
var presentationTime = objc.RegisterName("presentedTime")

func observePresentation(d ca.MetalDrawable) {
 if observer==0 {
  observer=objc.NewBlock(func(_ objc.Block, drawable objc.ID){
   queued,ok:=submitted.LoadAndDelete(drawable)
   if !ok {panic("missing submission")}
   fmt.Printf("frame %d %.9f\n",queued,objc.Send[float64](drawable,presentationTime))
  })
 }
 submitted.Store(objc.ID(uintptr(d.Drawable())),time.Now().UnixNano())
 d.AddPresentedHandler(observer)
}
""")
