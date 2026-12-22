# Playing Gotris

Fill a horizontal row to clear it. The outline shows where your piece will land. Keep the stack low enough for new pieces to enter the playfield.

![Gotris title screen with Solo, PvP and VS CPU](images/gotris.png)

Choose **Solo**, **PvP** or **VS CPU** with **← / →**, **A / D** or the controller D-pad. **Tab** switches between PvP and VS CPU. With VS CPU selected, press **↑ / ↓** or **W / S** to change the [difficulty](#computer-difficulty). Press **Enter**, controller **Start** or the bottom face button to begin.

Press **P** or controller **Start** for the [pause menu](#pause-and-options). Gotris remembers the mode, difficulty and mute setting until you close the window.

In Solo, watch the blue gopher above your score. It jumps when you clear a row and starts to shake and sweat when your stack reaches the top five rows. Only locked blocks count. The gopher settles down once you bring the stack back below that mark.

## Controls

| Keyboard | Xbox layout | PlayStation layout | Action |
| --- | --- | --- | --- |
| Enter | Menu | Options | Start |
| ↑ / ↓ or W / S | D-pad ↑ / ↓ | D-pad ↑ / ↓ | Move the selection in Pause or Game Over |
| Enter | A | ✕ | Choose the highlighted action |
| A / D | D-pad ← / → | D-pad ← / → | Move left / right |
| W, ↑ or → | A | ✕ | Rotate clockwise |
| Z or ← | B | ○ | Rotate counterclockwise |
| S or ↓ | D-pad ↓ | D-pad ↓ | Lower one row or hold to fall faster |
| Space | D-pad ↑ | D-pad ↑ | Drop to the outline and lock |
| C | LB or RB | L1 or R1 | Hold or swap pieces |
| Enter or Backspace | A or B | ✕ or ○ | Close Help and return to Pause |
| O | X | □ | Open or close Options on the title or pause screen |
| P | Menu | Options | Open the pause menu or resume |
| R | Y | △ | Return to the main menu (confirm during play) |
| Esc | B on title screen | ○ on title screen | Open the quit confirmation |

Gotris uses the first standard controller recognized by Turbo Graphics. Connect it before launch or during play. The menu shows **P1** for Solo and VS CPU or **P2** for local PvP. In split-screen games, look for the controller icon beside the assigned player's name.

Gold highlights show which physical button to press, regardless of the letters or symbols printed on the controller. Release any buttons held while connecting or returning to the window, then use the D-pad for movement. The keyboard stays available.

Unplugging the controller restores keyboard prompts. If you were playing with the controller, the game also pauses. Press **P** or reconnect and press **Start** to resume.

On macOS, Gotris turns off VSync while a controller is connected and the window is focused. This reduces the delay between a tap and the visible move, but you may see occasional screen tearing.

## Pause and Options

Press **P** or controller **Start** to pause. Pause hides the stack, active piece, landing outline, Hold and Next on every board. The gophers doze off while play is frozen. Choose **Resume** to wake them up and continue, or **Options** to change sound. You can also open **Options** from the title screen with **O** or the left face button.

On the title screen, choose **Options → Credits** to view the [gopher artwork credits](../NOTICE). Press **Enter**, **Backspace** or the bottom or right face button to return to Options.

Resuming reveals the playfield, Hold and Next for a **3, 2, 1** countdown. The gophers open their eyes and hop as play approaches. Both boards, the CPU and all piece timers stay frozen for three seconds. You can press **P** or **Start** to pause again. A controller disconnect or loss of focus during the countdown also returns you to Pause.

Choose **Restart** to start a fresh game in the same mode. This clears the boards, scores and pending attacks for both players and deals new pieces. The CPU difficulty, controller assignment and sound setting stay the same.

Choose **Main Menu** to return to mode selection. Pressing **R** or the top face button also opens the Main Menu confirmation during play.

During play, both **Restart** and **Main Menu** ask for confirmation with **Cancel** selected. Move down to the action and press **Enter** or the bottom face button to confirm. **Cancel**, **Backspace** or the right face button returns you to play or the menu you were using.

Move through the menus with **↑ / ↓**, **W / S** or the D-pad. Confirm with **Enter** or the bottom face button. Select **Mute** to switch it on or off. Choose **Back**, press **Backspace** or use the right face button to return to the previous menu.

Switching away from the Gotris window freezes play. The game also pauses if it stalls for more than a quarter of a second. Press **P** or **Start** to resume. The start screen, Help, an existing pause and the game-over screen stay as you left them.

Choose **Help** in the pause menu to see the controls for your game mode. When a controller is connected, Help shows its buttons alongside the keyboard shortcuts. Press **Enter**, **Backspace** or the bottom or right face button to return to Pause with **Help** still selected. The boards stay hidden and the game stays paused until you resume.

## Quitting Gotris

Press **Esc** or close the window to open **Quit Game?**. On macOS, **⌘W** and **⌘Q** also open this prompt. On the title screen you can use the controller’s right face button.

The prompt starts on **Cancel**. Move to **Quit** and press **Enter** or the bottom face button to exit. **Backspace** or the right face button cancels. If you were playing, you get the full countdown before play resumes. If you were in a menu, cancelling returns to the same selection.

## After game over

**Restart** is selected by default and keeps the same settings. Use **↑ / ↓**, **W / S** or the D-pad to switch between **Restart** and **Main Menu**. Press **Enter** or the bottom face button to choose. Both actions take effect immediately.

In local PvP, either player can move the shared selection on both boards. **R** or the top face button still returns directly to the main menu.

## Split-screen versus

Select **PvP** for two local players or **VS CPU** to play against the computer. The shortcuts `make versus` and `make cpu` open the menu with the corresponding option highlighted.

| Action | Player 1 | Player 2 |
| --- | --- | --- |
| Move | A / D | ← / → |
| Rotate clockwise | W | ↑ |
| Rotate counterclockwise | Z | J |
| Soft drop | S | ↓ |
| Hard drop | Space | K |
| Hold | C | L |

One controller can take over Player 2 in a local match, or Player 1 against the computer. The [controller buttons](#controls) work as in solo play. Both players share the pause menu and sound setting.

Two local players receive the same sequence of pieces at their own pace. The computer gets its own shuffled bags and always starts with a different shape. Later pieces can match by chance. Each side has a separate Hold, queue, score and level. The first player to top out loses, regardless of score. If both top out on the same tick, the match ends in a draw.

The gophers above the attack counters react to their own boards just as in Solo. The robot in VS CPU does the same.

### Computer difficulty

Set the difficulty before starting. The right board shows your choice throughout the match.

| Difficulty | How the computer plays |
| --- | --- |
| Easy | Moves slowly, tries the starting orientation and one clockwise turn, and skips Hold. |
| Medium (default) | Considers all rotations and Hold when placing the current piece. |
| Hard | Moves faster, plans one piece ahead and builds toward multi-row attacks while the stack is low. |

### Attacks and defense

Clearing two, three or four rows at once attacks with **one, two or four** garbage rows respectively. A single sends none. Your attack cancels your incoming rows first. If both players attack on the same tick, their remaining attacks cancel each other row for row.

The center panel shows how many rows each player has **sent** and how many are **incoming**. Incoming rows wait until you lock a piece without clearing a row. The stack then rises before your next piece enters. All gray rows in that delivery share one open column.

For example, if two rows are incoming and you clear four, you cancel both and send two back. Hold and row clears both defer delivery.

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

In Solo the sky changes every 3 levels (30 cleared rows). The opening sunset gives way to moonlight at level 4, northern lights at level 7 and sunrise at level 10. At level 13, the title and scenery glitch like an old arcade machine. The board and controls still work as usual. Sunset returns at level 16 and the cycle repeats. Split-screen matches keep the shared sunset.

## Playfield

The [playfield](https://www.tetris.wiki/Tetris_Guideline) has 10 columns, 20 visible rows and 20 hidden rows above them. Each piece starts in the bottom two hidden rows and immediately steps down one row if there is room. Hidden blocks participate in collisions and can move into view when you clear rows.

The game ends with a descending fanfare if a new piece overlaps an occupied cell at spawn or if a piece locks entirely above the visible field. If the stack blocks only the first downward step, you can still move or rotate before the lock timer expires.

## Sound

Use **Options → Mute** to silence all effects immediately. Returning to the main menu keeps your choice. Sound starts on whenever you open the game.

Starting a game plays a short jingle. Two notes descend when you pause and rise when you resume. A successful rotation makes a short chirp. A hard drop lands with a thump. After a soft drop or natural fall, a quieter tap marks the moment the piece locks in place. Storing or swapping a piece plays a quick two-note blip. When completed rows flash, the game plays one note per row, with a longer final note for a four-row clear.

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
