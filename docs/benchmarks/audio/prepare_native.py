"""Instrument temporary exports of 5d0bddc and ff6c23d for the same replay."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
template = Path(__file__).with_name("native.go.txt").read_text()

for build in ("before", "current"):
    out = root / ("native-" + build)
    out.mkdir()
    for src in (root / build).iterdir():
        if src.suffix in (".go", ".mod", ".sum"):
            (out / src.name).write_bytes(src.read_bytes())
    perf = out / "performance_test.go"
    perf.write_text(perf.read_text().replace(
        'switch mode := os.Getenv(perfEnv); mode {',
        'switch mode := os.Getenv(perfEnv); mode {\ncase "audio": runAudioReplay()'))
    if build == "before":
        setup = """done := make(chan struct{})
        shortcut := skyShortcut{onUnlock: func() {
            go func() { playUnlockChime(); close(done) }()
        }}"""
        frame = "drawn := g.frame(screen, c, frameStep)"
        check = "<-done"
    else:
        setup = """done := make(chan struct{})
        sounds := make(soundQueue, 8)
        go func() { sounds.run(); close(done) }()
        shortcut := skyShortcut{onUnlock: func() { sounds.play(unlockSound) }}"""
        frame = """drawn, events := g.frame(screen, c, frameStep)
        sounds.playEvents(events)"""
        check = """close(sounds)
        <-done
        fmt.Println("plays by sound ID", plays)
        if plays != [soundCount]int{1,1,1,1,9,9,3,2,2,2,1} {
            panic("unexpected sound counts")
        }"""
        audio = out / "sound.go"
        audio.write_text(audio.read_text().replace(
            "player.Play()", "player.Play(); plays[id]++") + "\nvar plays [soundCount]int\n")
    replay = template.replace("// AUDIO SETUP", setup).replace("// FRAME", frame)
    (out / "native_test.go").write_text(replay.replace("// AUDIO CHECK", check))
