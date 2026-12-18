# Gotris

A small falling-block game written in Go with [Turbo Graphics](https://github.com/cliffom/turbo-go#first-drawing). Fit seven four-square shapes into a 10 × 20 playfield to clear rows.

![Gotris with an empty board and a prompt to press Enter to start](gotris.png)

## Play

With Go 1.27.5 or newer, run `go run .` in this directory. In Turbo Go, open `tgo main.go` and press **Ctrl+R**.

Press **Enter** or the controller's **Start** button to start on an empty board. The outline shows where the falling piece will land. Press **H** at any time to see the keyboard controls. Play freezes until you close Help. If the game was already paused, it stays paused.

The **Next** panel below **Hold** shows the next six pieces in order, with the first one enlarged. Gotris shuffles one of each shape into a bag and deals all seven before shuffling again. The same shape can appear twice in a row when one bag ends and the next begins.

| Keyboard | Xbox layout | PlayStation layout | Action |
| --- | --- | --- | --- |
| Enter | Menu | Options | Start |
| A / D | D-pad ← / → | D-pad ← / → | Move left / right |
| W, ↑ or → | A | ✕ | Rotate clockwise |
| Z or ← | B | ○ | Rotate counterclockwise |
| S or ↓ | D-pad ↓ | D-pad ↓ | Lower one row or hold to fall faster |
| Space | D-pad ↑ | D-pad ↑ | Drop to the outline and lock |
| C | LB or RB | L1 or R1 | Hold or swap pieces |
| H | View | Share / Create | Show or close Help |
| M | X | □ | Mute or unmute all sound effects |
| P | Menu | Options | Pause or resume |
| R | Y | △ | Reset to the start screen |
| Esc | — | — | Quit |

Gotris uses the first controller with a standard Ebitengine layout. Connect it before launch or during play. Release any buttons held while connecting, then use the D-pad for movement. The keyboard stays available. If the controller disconnects while you're using it, the game pauses. Press **P** or reconnect and press **Start** to resume.

On macOS, Gotris turns off VSync while a controller is connected and the window is focused. This reduces the delay between a tap and the visible move, but you may see occasional screen tearing.

Both directions use the [Super Rotation System](https://www.tetris.wiki/Super_Rotation_System). If a turn is obstructed, Gotris tries the prescribed offsets in order and takes the first one that fits. The I piece has its own offsets. The O piece stays in place.

The **M** prompt above Help shows the action available on every screen. Press **M** to mute all effects, then press it again to unmute. Resetting with **R** keeps your choice. Sound starts on whenever you open the game.

Starting a game plays a short jingle. Two notes descend when you pause and rise when you resume. A successful rotation makes a short chirp and a hard drop lands with a thump. When completed rows flash, the game plays one note per row, with a longer final note for a four-row clear.

Press **C** to store a piece and bring in the next one. Once the Hold panel has a piece, **C** swaps it back in at the top in its original orientation. The Hold label dims until you lock a piece and can swap again.

Gotris uses [extended placement](https://www.tetris.wiki/Tetris_Guideline#Lock_Down). A piece locks after **500 ms** on the floor or stack at any level. After first contact, each successful sideways move or turn restarts the timer. Blocked inputs and soft drops do not reset it. Press **Space** to drop and lock immediately.

The **15th adjustment** locks the piece if it is resting on a surface. If a move or kick lifts it, it locks on the next contact unless it descends below its previous lowest position. Reaching a new low restores all 15 adjustments.

Gotris uses the [Marathon speed curve](https://tetris.wiki/Marathon#Speed_curve). Level 1 starts at one second per row. Every 10 cleared rows advances one level. Speed stops increasing at level 15, but the level counter keeps going.

The sky changes every 10 levels. The opening sunset gives way to moonlight at level 11, northern lights at level 21 and sunrise at level 31. At level 41, the title and scenery glitch like an old arcade machine. The board and controls still work as usual. The cycle starts over at level 51.

## Playfield

The [playfield](https://www.tetris.wiki/Tetris_Guideline) has 10 columns, 20 visible rows and 20 hidden rows above them. Each piece starts in the bottom two hidden rows and immediately steps down one row if there is room. Hidden blocks participate in collisions and can move into view when you clear rows.

The game ends with a descending fanfare if a new piece overlaps an occupied cell at spawn or if a piece locks entirely above the visible field. If the stack blocks only the first downward step, you can still move or rotate before the lock timer expires.

## Scoring

Gotris follows the [modern scoring table](https://tetris.wiki/Scoring#Recent_guideline_compatible_games). Multiply the points below by your level **before** the clear, up to a maximum multiplier of 15.

| Action | No rows | 1 row | 2 rows | 3 rows | 4 rows |
| --- | ---: | ---: | ---: | ---: | ---: |
| Regular placement | 0 | 100 | 300 | 500 | 800 |
| Mini T-spin | 100 | 200 | 400 | — | — |
| Full T-spin | 400 | 800 | 1,200 | 1,600 | — |
| Perfect clear bonus | — | 800 | 1,200 | 1,800 | 2,000 |

- **T-spins.** Rotate a T into a slot with at least three occupied corners. The rotation must be its last successful move. A [full T-spin](https://tetris.wiki/T-Spin) requires both corners on the pointing side or the fifth SRS kick. Other qualifying spins count as Minis.
- **Combos.** Clear rows with consecutive pieces. The second clear earns 50 extra points, the third earns 100, and each additional clear adds another 50. A placement without a clear resets the combo.
- **Back-to-back.** A four-row clear or a T-spin that clears rows turns on **B2B**. While on, the next qualifying clear earns 1.5× its base points. An ordinary one-, two-, or three-row clear breaks the chain. Placing a piece without clearing rows leaves it intact.
- **Perfect clears.** Empty the board to add the perfect clear bonus. A back-to-back four-row perfect clear adds 3,200 instead of 2,000.
- **Drops.** Soft drops earn 1 point per cell and hard drops earn 2. These points are awarded immediately without multipliers.

## Code

[main.go](main.go) runs the Turbo Graphics animation loop. [controller.go](controller.go) reads standard gamepads directly through Ebitengine. [input.go](input.go) combines keyboard and controller actions and handles movement repeats. [game.go](game.go) handles movement, collisions and locking. [piece.go](piece.go) defines the shapes and shuffles each bag. [rotation.go](rotation.go) handles rotations and wall kicks. [scoring.go](scoring.go) detects T-spins and scores placements. [draw.go](draw.go) renders the playfield. [hud.go](hud.go) holds the labels, score panel and prompts. [sky.go](sky.go) and [font.go](font.go) draw the scenery and lettering.

Run `go test ./...` to check the game rules and rendering.

### Checking a Turbo Graphics upgrade

Run `go test -count=1 -run '^TestRenderHashes$' .` before and after upgrading. The test runs without a window and compares 216 offscreen frames against the [saved SHA-256 hashes](testdata/render_hashes.txt). Each hash covers the full canvas in row-major RGB order.

| Frame indices | Coverage |
| --- | --- |
| 0–119 | Gameplay replay, including idle steps that retain the previous picture |
| 120–147 | Playing, paused, game-over and ready screens for each of the seven pieces |
| 148–211 | Four-row clear animation sampled every 5 ms |
| 212–214 | Northern lights, sunrise and arcade glitch at levels 21, 31 and 41 |
| 215 | Help screen and unmute prompt with sound muted |

The first mismatch reports the frame, scene and both hashes. Investigate unexpected differences before changing the baseline. For an intentional visual change, inspect the new rendering, then regenerate and review the affected entries.

```sh
go test -count=1 -run '^TestRenderHashes$' . -args -update-render-hashes
git diff -- testdata/render_hashes.txt
go test ./...
```

## Performance

Gotris targets 60 FPS, with a frame budget of about 16.67 ms. See the [performance baseline](benchmarks/README.md) for measurements and instructions to rerun the gameplay, drawing, memory and frame pacing benchmarks.
