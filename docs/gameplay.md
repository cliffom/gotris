# Playing Gotris

Fill a horizontal row to clear it. The outline shows where your piece will land. Keep the stack low enough for new pieces to enter the playfield.

![Gotris start screen with the Hold, Score and Next panels beside the playfield](images/gotris.png)

## Controls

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

Gotris uses the first standard controller recognized by Turbo Graphics. Connect it before launch or during play. Release any buttons held while connecting or returning to the window, then use the D-pad for movement. The keyboard stays available. If the controller disconnects while you're using it, the game pauses. Press **P** or reconnect and press **Start** to resume.

On macOS, Gotris turns off VSync while a controller is connected and the window is focused. This reduces the delay between a tap and the visible move, but you may see occasional screen tearing.

Switching away from the Gotris window freezes play. The game also pauses if it stalls for more than a quarter of a second. Press **P** or **Start** to resume. The start screen, Help, an existing pause and the game-over screen stay as you left them.

Press **H** to see the keyboard controls. Opening Help freezes play. If the game was already paused, closing Help leaves it paused.

## Landing outline

The ghost shows where the current piece will land. All seven pieces use the same dashed ivory outline. Move or rotate the piece to adjust its landing spot, then press **Space** or **D-pad ↑** to drop it there.

![A falling T above its dashed ivory landing outline](images/gotris-dashed-ghost.png)

## Preview and hold

The **Next** panel at the top right shows the next six pieces in order. The large piece above the divider comes first. The smaller **Hold** panel sits below the queue.

Gotris shuffles one of each shape into a bag and deals all seven before shuffling again. The same shape can appear twice in a row when one bag ends and the next begins.

Press **C** to store a piece and bring in the next one. Once the Hold panel has a piece, **C** swaps it back in at the top in its original orientation. The Hold label dims until you lock a piece and can swap again.

## Rotation and locking

Both directions use the [Super Rotation System](https://www.tetris.wiki/Super_Rotation_System). If a turn is obstructed, Gotris tries the prescribed offsets in order and takes the first one that fits. The I piece has its own offsets. The O piece stays in place.

Gotris uses [extended placement](https://www.tetris.wiki/Tetris_Guideline#Lock_Down). A piece locks after **500 ms** on the floor or stack at any level. After first contact, each successful sideways move or turn restarts the timer. Blocked inputs and soft drops do not reset it. Press **Space** to drop and lock immediately.

The **15th adjustment** locks the piece if it is resting on a surface. If a move or kick lifts it, it locks on the next contact unless it descends below its previous lowest position. Reaching a new low restores all 15 adjustments.

## Levels and backgrounds

Gotris uses the [Marathon speed curve](https://tetris.wiki/Marathon#Speed_curve). Level 1 starts at one second per row. Every 10 cleared rows advances one level. Speed stops increasing at level 15, but the level counter keeps going.

The sky changes every 3 levels (30 cleared rows). The opening sunset gives way to moonlight at level 4, northern lights at level 7 and sunrise at level 10. At level 13, the title and scenery glitch like an old arcade machine. The board and controls still work as usual. Sunset returns at level 16 and the cycle repeats.

## Playfield

The [playfield](https://www.tetris.wiki/Tetris_Guideline) has 10 columns, 20 visible rows and 20 hidden rows above them. Each piece starts in the bottom two hidden rows and immediately steps down one row if there is room. Hidden blocks participate in collisions and can move into view when you clear rows.

The game ends with a descending fanfare if a new piece overlaps an occupied cell at spawn or if a piece locks entirely above the visible field. If the stack blocks only the first downward step, you can still move or rotate before the lock timer expires.

## Sound

The **M** prompt above Help shows the action available on every screen. Press **M** to mute all effects, then press it again to unmute. Resetting with **R** keeps your choice. Sound starts on whenever you open the game.

Starting a game plays a short jingle. Two notes descend when you pause and rise when you resume. A successful rotation makes a short chirp and a hard drop lands with a thump. Storing or swapping a piece plays a quick two-note blip. When completed rows flash, the game plays one note per row, with a longer final note for a four-row clear.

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
