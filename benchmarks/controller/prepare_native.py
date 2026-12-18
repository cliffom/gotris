"""Build the audio workload against two temporary Gotris source exports."""
from pathlib import Path
import sys

root = Path(sys.argv[1])
here = Path(__file__).parent
template = (here.parent / "audio/native.go.txt").read_text()

for version in ("before", "current"):
    out = root / ("native-" + version)
    out.mkdir(exist_ok=True)
    for src in (root / version).iterdir():
        if src.suffix in (".go", ".mod", ".sum"):
            (out / src.name).write_bytes(src.read_bytes())
    perf = out / "performance_test.go"
    switch = "switch mode := os.Getenv(perfEnv); mode {"
    perf.write_text(perf.read_text().replace(switch, switch + '\ncase "audio": runAudioReplay()'))
    audio = out / "sound.go"
    code = audio.read_text().replace("player.Play()", "player.Play(); plays[id]++")
    code = code.replace("if id == stopSounds {", "if id == stopSounds { stops++")
    audio.write_text(code + "\nvar plays [soundCount]int\nvar stops int\n")

    main = (out / "main.go").read_text()
    dispatch = main[main.index("_, events := g.frame"):main.index("return true\n\t})")]
    dispatch = dispatch.replace("_, events", "drawn, events").replace("c, dt)", "c, frameStep)")
    setup = """
    done := make(chan struct{})
    sounds := make(soundQueue, 8)
    go func() { sounds.run(); close(done) }()
    mode := os.Getenv("MUTE_MODE")
    want := [soundCount]int{1,1,1,1,9,9,3,2,2,2,1}
    wantStops := 0
    switch mode {
    case "on":
    case "muted":
        want = [soundCount]int{}
        wantStops = 1
    case "toggle":
        want = [soundCount]int{startSound:1,gameOverSound:1,turnSound:4,
            dropSound:4,singleSound:1,tripleSound:1,quadSound:2}
        wantStops = 3
    default: panic("unknown MUTE_MODE")
    }
    """
    check = """
    close(sounds)
    <-done
    fmt.Println("plays by sound ID", plays, "stops", stops)
    if plays != want || stops != wantStops { panic("unexpected audio counts") }
    """
    replay = template.replace("offset := g.sceneOffset", "offset, muted := g.sceneOffset, g.muted")
    replay = replay.replace("g.sceneOffset = offset", "g.sceneOffset, g.muted = offset, muted")
    replay = replay.replace("850, 1085}", "850, 1085, 60, 300, 540, 900, 1095, 1155}")
    replay = replay.replace("pressed := in.KeyPressed", """pressed := in.KeyPressed
        mute := mode == "muted" && i == -60 || mode == "toggle" &&
            (i == 60 || i == 300 || i == 540 || i == 900 || i == 1095 || i == 1155)""")
    if version == "before":
        setup += main[main.index("shortcut :="):main.index("err = screen.Animate")]
        replay = replay.replace("shortcut.cycle(pressed)", "shortcut.cycle(pressed), mute: mute")
    else:
        setup += main[main.index("var pad controller"):main.index("sounds :=")]
        setup += main[main.index("input.shortcut.onUnlock"):main.index("err = screen.Animate")]
        setup += """
        shortcut := &input.shortcut
        controllerMode := os.Getenv("PAD") == "1"
        var polls, hardware, count int
        var measured bool
        var last time.Time
        var spans, costs [frames*3]time.Duration
        """
        # Keep the deterministic step schedule. Read the live device but
        # substitute scripted actions only on regular ticks. The separate
        # display probe measures the immediate, between-tick press path.
        timing = """
        sampled := time.Now()
        pad.poll(false)
        display.update(controllerMode)
        var delay time.Duration
        if controllerMode { delay = clock.pollDelay(sampled, padInput{}, in.KeyPressed) }
        if i > 0 && i <= frames {
            if !last.IsZero() { spans[count] = sampled.Sub(last); count++ }
            last = sampled
            if pad.connected { hardware++ }
            costs[polls] = time.Since(sampled)
            polls++
        }
        if delay > 0 { time.Sleep(delay); return true }
        now := clock.controllerFrame(sampled, padInput{})
        """
        replay = replay.replace("now := clock.wait()", timing)
        replay = replay.replace("if i == 0 {", "if i == 0 && !measured { measured = true")
        replay = replay.replace("cycleSky: shortcut.cycle(pressed)", "mute: mute")
        dispatch = """
        var b padButtons
        if c.start || c.pause { b |= padStart }
        if c.rotate != 0 { b |= padA }
        if c.drop { b |= padUp }
        if c.hold { b |= padLB }
        if c.mute { b |= padX }
        if !controllerMode { b = 0 }
        mapped := input.read(&g, frameStep, pressed, in.KeyDown, padInput{pressed:b, held:b})
        c.cycleSky = mapped.cycleSky
        // The original workload enters the shortcut without moving the piece.
        enteringCode := i >= 260 && i < 260+len(contraCode)
        if controllerMode && !enteringCode {
            if mapped != c { panic("controller action mismatch") }
            c = mapped
        }
        """ + dispatch
        check += """
        fmt.Printf("controllerMode=%v callbacks=%d mappedDeviceCallbacks=%d\\n", controllerMode,polls,hardware)
        summarize("callback interval", spans[:count])
        summarize("poll and pacing setup", costs[:polls])
        """
    replay = replay.replace("// AUDIO SETUP", setup).replace("// FRAME", dispatch)
    replay = replay.replace("// AUDIO CHECK", check)
    (out / "native_test.go").write_text(replay)
