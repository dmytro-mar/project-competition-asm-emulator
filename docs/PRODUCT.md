# ASM Simulator: product description

## What it is and who it is for

ASM Simulator is a browser game about building a small retro computer and programming it in **LC-3 assembly**, the teaching architecture used in many university computer-organisation courses. You write real programs, the game checks them against test cases and pays you for passing, and you spend the money on parts that make your computer faster, give it more memory and let it draw pixels.

It is for:

- **Students** in an assembly or computer-architecture course who want practice with a goal and instant feedback, instead of a bare simulator.
- **Hobbyists** who like programming puzzles and retro computers.
- **Teachers** who want a free, install-free LC-3 environment with a built-in debugger and auto-checked exercises.

It runs in any modern browser, on desktop or phone, with nothing to install: https://dmytro-mar.github.io/project-competition-asm-emulator/

## The game loop

1. **Take a challenge.** Each one is a short task, like "print a staircase of digits" or "draw a red square".
2. **Write and debug the program** on the Workbench: a code editor with LC-3 highlighting, error marks on the right lines, breakpoints and a step-by-step debugger.
3. **Check it.** The game runs it against the challenge's test cases. Pass them all and the reward is paid, once.
4. **Upgrade the PC** in the Shop: a faster CPU, more RAM, a monitor that can show pixels.
5. **Run anything** on the Computer screen: your programs and the samples show their output, pixels and popups on the in-game monitor, and read keys you type.

## Screens

### Workbench: write and debug

![The Workbench: editor and debugger](img/workbench.png)

- Pick a sample or write your own program. **Assemble** (or Ctrl+Enter) loads it; mistakes are underlined on their lines with the reason.
- Click a line number (or press F9) to set a breakpoint. **Run** stops there; **Step** runs one instruction. Registers, flags and memory (with each word shown as an instruction) update live, and the current line is highlighted.
- **Clock** sets the speed, from 10 Hz (watch every instruction) up to what your CPU allows.

### Computer: see it run

![The Computer screen with a program's drawing](img/computer.png)

The program's text output and pixels appear on the monitor in a small pixel-art room. Type in the Keyboard field to send keys. When a program has drawn on the screen, its text shows in small popups over the picture; **Log** shows everything it printed.

### Challenges: earn money

![The Challenges tab](img/challenges.png)

Each card shows the task and its reward. **Start** opens the challenge's starter code (with a hint) in the editor; your code for each challenge is kept while you try others. **Check** lists every test case as passed or failed, with what was expected and what your program printed:

![A failed check: the program stops one row early](img/check.png)

### Shop: upgrade the PC

![The Shop](img/shop.png)

Parts are bought in tiers: each needs the one before it. A bought part is installed at once; parts you own can be swapped back for free. Locked parts show only as a silhouette until you own the tier before.

## Rules

- You start with **$100** and the free starter parts: a 100 Hz CPU, 4K words of RAM and a text terminal.
- Money comes from challenges. Each challenge pays its reward **the first time** you pass it; passing again pays nothing.
- A challenge passes only when **every** test case passes. A case fails when the output differs, the program stops with an error, waits for more keys than the test types, or runs longer than 2,000,000 instructions.
- Checks run on **your installed parts**: a program bigger than your RAM does not load, and the drawing challenge needs a monitor with pixels. The CPU speed does not matter for checks, which always run as fast as possible.
- Programs load only into the RAM you have installed, from address x3000 up.
- Progress is saved in your browser automatically. **Reset progress** in the Shop starts over.

## Parts and prices

| Kind | Part | Price | Needs | What it does |
|---|---|---|---|---|
| CPU | Abacus 100 | free | — | up to 100 Hz |
| CPU | Tick 1K | $40 | Abacus 100 | up to 1 kHz |
| CPU | Tock 10K | $120 | Tick 1K | up to 10 kHz |
| CPU | Pulse 100K | $300 | Tock 10K | up to 100 kHz |
| CPU | Turbo 1M | $800 | Pulse 100K | up to 1 MHz |
| RAM | 4K RAM stick | free | — | 4,096 words from x3000 |
| RAM | 8K RAM stick | $60 | 4K | 8,192 words |
| RAM | 16K RAM stick | $150 | 8K | 16,384 words |
| RAM | 36K RAM bank | $400 | 16K | 36,864 words, all user memory up to video memory |
| Monitor | Text terminal | free | — | text only; programs that draw show nothing |
| Monitor | Mono screen | $100 | Text terminal | 128×124 pixels in one colour |
| Monitor | Colour screen | $250 | Mono screen | 128×124 pixels in 32,768 colours |

All parts together cost $2,220.

## Challenges

| Challenge | Task | Reward |
|---|---|---|
| Two lines | Print `Hello,` and `World!` on two lines | $100 |
| Stairs | Print `1`, `22`, `333`, `4444`, `55555`, one per line (a loop inside a loop) | $200 |
| Add two digits | Read two digit keys and print their sum | $250 |
| Shout | Read a line and print it in uppercase | $350 |
| Reverse | Read a word and print it backwards | $500 |
| Red square | Draw a 10×10 red square at (20, 30); needs a pixel monitor | $750 |

Together with the starting money, the challenges pay $2,250: enough to buy every part.

## How to win

There is no end screen yet. The goal is to **solve every challenge and build the full PC**: the six rewards pay for every part, with the last one buying the Turbo 1M CPU. Along the way you choose the order: for example a pixel monitor early for the drawing samples and the Red square, or speed first to watch animations like the Bouncing ball smoothly (see [Economy](ECONOMY.md)).

## Samples to learn from

Eight sample programs show the main techniques: printing text (Hello world), reading keys (Echo keys), loops (Countdown loop), arrays and decimal output (Array sum), subroutines (Factorial), drawing with the `DRAW_PIXEL` trap (Drawing pixels), reading the keyboard directly to move a pen (Keyboard paint), and an animation that reads its own pixels (Bouncing ball).
