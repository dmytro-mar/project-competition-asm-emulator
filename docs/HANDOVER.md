# Handover: ASM Simulator

A browser game where you build a retro PC and program it in real LC-3 assembly. Team 6, Project Competition 2026.

## Links

| What | Where |
|---|---|
| Play (GitHub Pages) | https://dmytro-mar.github.io/project-competition-asm-emulator/ |
| Code | https://github.com/dmytro-mar/project-competition-asm-emulator |
| Overview (slides with speaker notes) | https://drive.google.com/file/d/1pXTH9hKcoGNdx5Q042Zs3Sdy0mhDcKbV/view |
| Run locally | [README](../README.md#run-it-locally-about-10-minutes) |
| Product description | [PRODUCT.md](PRODUCT.md) |
| Technical documentation | [TECHNICAL.md](TECHNICAL.md) |
| Economy and monetisation | [ECONOMY.md](ECONOMY.md) |

## See it in 2 minutes

1. Open the game link. It starts on the **Workbench** with the Hello world sample already assembled.
2. Press **Run**, then open the **Computer** tab: `Hello, world!` is on the in-game monitor.
3. Open **Challenges**, press **Start** on *Two lines*. Replace the starter with this and press **Check**:

   ```asm
           .ORIG x3000
           LEA   R0, A
           PUTS
           LD    R0, NL
           OUT
           LEA   R0, B
           PUTS
           HALT
   NL      .FILL #10
   A       .STRINGZ "Hello,"
   B       .STRINGZ "World!"
           .END
   ```

   The check passes and pays $50; the balance in the header becomes $150.
4. Open **Shop** and buy the **Mono screen** ($100). Back on the Workbench, pick the *Drawing pixels* sample, press **Run** and look at the Computer tab: the program now draws.
5. Reload the page: money, parts and the solved challenge are still there.

## What was done

- **An LC-3 emulator in Go**, compiled to WebAssembly and run in a Web Worker: every instruction except `RTI` (there are no privilege levels), memory-mapped keyboard and display, a 128×124 framebuffer with 15-bit colour, and a text popup overlay.
- **The in-game OS** written in LC-3 assembly: `GETC`, `OUT`, `PUTS`, `IN`, `PUTSP`, `HALT` and the game's own `DRAW_PIXEL`.
- **An assembler** that produces the same bytes as the reference `lc3as`, with every error reported on its line, and a **disassembler** that round-trips.
- **A workbench:** a CodeMirror editor with LC-3 highlighting, error marks, breakpoints and current-line highlight; a debugger with run, pause, step, clock speed, registers, flags and a memory view.
- **The game:** 6 auto-checked challenges with rewards, a shop of 12 parts in 3 kinds that really change the emulated hardware (clock, RAM size, display), and a pixel-art room around the in-game monitor.
- **Saving** progress in the browser, with validation of every saved field.
- **8 sample programs**, from Hello world to an animation that reads its own pixels.
- **CI/CD:** lint and every test suite on each pull request; `main` deploys to GitHub Pages.

About 3,800 lines of Go and 3,000 lines of JavaScript (without tests and the vendored editor).

## What is tested

| Suite | Count | Covers |
|---|---|---|
| Go unit tests (`make test`) | 151 test and fuzz functions | instructions, devices, OS traps, assembler against `lc3as`, disassembler round-trip, samples, runner timing and breakpoints, parts catalog, every challenge with a correct and a wrong solution |
| Node tests (`make test-web`) | 62 test cases, 94 runs with the window sizes | the real `main.wasm` over the message protocol, shop and save rules, sprites, and page tests in headless Chrome: editor, debugger, monitor, shop, challenges, saving, room layout at 28 window sizes from phones to desktops |
| Lint (`make lint`) | golangci-lint 2.15.0 | native and `js/wasm` builds, run by a pre-commit hook and CI |

Details: [How it was tested](TECHNICAL.md#how-it-was-tested).

## Known limitations

- **The economy is not balanced yet.** The starting money and all rewards add up to $980, while all parts cost $2,220: the top CPU and RAM cannot be bought, and nothing is left to earn after the sixth challenge. The fix (more challenges, and challenges that need the hardware) is described in [ECONOMY.md](ECONOMY.md#balance-what-is-not-right-yet).
- **CPU speed does not matter for challenges.** Checks run as fast as possible, so faster CPUs only make programs on the Computer screen run faster.
- **Only 6 challenges**, about 1.5–2.5 hours of play, and no end screen.
- **Progress lives in one browser.** There are no accounts, so it does not move between devices, and clearing site data deletes it. A player can edit the save by hand; restoring still enforces the rules.
- **Browsers:** the automated page tests run only in Chrome (headless). The game was used in Zen (Firefox-based) during development, but Safari and a full Firefox pass were not tested.
- **Phones:** every screen fits a phone, but writing assembly on a touch keyboard is slow; the game is meant for a desktop or a tablet with a keyboard.
- **No sound, no onboarding tutorial.** A new player is expected to know some LC-3 or learn it from the samples.
- **No privilege levels**, as in the reference LC-3 VM: a program can overwrite the OS in memory while it runs (it cannot load over it).
- **The first load downloads about 1 MB** (the 3.5 MB `main.wasm`, compressed).
