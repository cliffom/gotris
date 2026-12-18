"""Adapt the audio replay to temporary exports of d035e5b and 7a87324."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
template = (Path(__file__).parent.parent / "audio/native.go.txt").read_text()

for build in ("before", "current"):
    out = root / ("native-" + build)
    out.mkdir()
    for src in (root / build).iterdir():
        if src.suffix in (".go", ".mod", ".sum"):
            (out / src.name).write_bytes(src.read_bytes())

    perf = out / "performance_test.go"
    switch = "switch mode := os.Getenv(perfEnv); mode {"
    perf.write_text(perf.read_text().replace(switch, switch + '\ncase "audio": runAudioReplay()'))

    # Reuse each revision's actual unlock handler and playback decisions.
    main = (out / "main.go").read_text()
    shortcut = main[main.index("shortcut :="):main.index("err = screen.Animate")]
    dispatch = main[main.index("_, events := g.frame"):main.index("return true\n\t})")]
    dispatch = dispatch.replace("_, events", "drawn, events").replace("c, dt)", "c, frameStep)")
    setup = """done := make(chan struct{})
    sounds := make(soundQueue, 8)
    go func() { sounds.run(); close(done) }()
    want := [soundCount]int{1,1,1,1,9,9,3,2,2,2,1}
    wantStops := 0
    """ + shortcut
    replay = template
    if build == "current":
        setup += """
        mode := os.Getenv("MUTE_MODE")
        switch mode {
        case "on":
        case "muted":
            want = [soundCount]int{}
            wantStops = 1
        case "toggle":
            want = [soundCount]int{startSound:1, gameOverSound:1, turnSound:4,
                dropSound:4, singleSound:1, tripleSound:1, quadSound:2}
            wantStops = 3
        default: panic("unknown MUTE_MODE")
        }
        """
        # Synthetic board resets every 120 frames must preserve the sound setting.
        replay = replay.replace("offset := g.sceneOffset", "offset, muted := g.sceneOffset, g.muted")
        replay = replay.replace("g.sceneOffset = offset", "g.sceneOffset, g.muted = offset, muted")
        replay = replay.replace("pressed := in.KeyPressed", """pressed := in.KeyPressed
        if mode == "muted" && i == -60 || mode == "toggle" &&
            (i == 60 || i == 300 || i == 540 || i == 900 || i == 1095 || i == 1155) {
            pressed = func(k graphics.Key) bool { return k == graphics.KeyM }
        }""")
        replay = replay.replace("shortcut.cycle(pressed)", "shortcut.cycle(pressed), mute: pressed(graphics.KeyM)")
        replay = replay.replace("850, 1085}", "850, 1085, 60, 300, 540, 900, 1095, 1155}")
        dispatch += """
        if c.mute && !drawn { panic("missing mute redraw") }
        """
    audio = out / "sound.go"
    code = audio.read_text().replace("player.Play()", "player.Play(); plays[id]++")
    code = code.replace("if id == stopSounds {", "if id == stopSounds { stops++")
    audio.write_text(code + "\nvar plays [soundCount]int\nvar stops int\n")
    check = """close(sounds)
    <-done
    fmt.Println("plays by sound ID", plays, "stops", stops)
    if plays != want || stops != wantStops { panic("unexpected audio counts") }"""
    replay = replay.replace("// AUDIO SETUP", setup).replace("// FRAME", dispatch)
    (out / "native_test.go").write_text(replay.replace("// AUDIO CHECK", check))
