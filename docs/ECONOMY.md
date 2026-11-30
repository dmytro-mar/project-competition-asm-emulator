# Economy and monetisation

Two economies matter: the **in-game** one (how a player earns and spends money, and how long that lasts) and the **real** one (how the game could make money). Nothing in the second part is implemented; it is a proposal with the numbers worked out.

## In-game economy

### Faucet and sinks

- **The only faucet is challenges.** Each pays its reward once, on the first pass. The player also starts with $100.
- **The only sink is parts.** Every part is bought once and kept; swapping between owned parts is free.
- There is no repeatable income and no recurring cost, so money cannot inflate and cannot be farmed: progress is measured by challenges solved.

| Source | Amount |
|---|---|
| Starting money | $100 |
| Two lines | $100 |
| Stairs | $200 |
| Add two digits | $250 |
| Shout | $350 |
| Reverse | $500 |
| Red square | $750 |
| **Total** | **$2,250** |

### Prices

Each tier costs about 2.5–3 times the one before it, so early upgrades come quickly and later ones are goals:

| Kind | Tiers (price) | Cost of the whole line |
|---|---|---|
| CPU | free → $40 → $120 → $300 → $800 | $1,260 |
| RAM | free → $60 → $150 → $400 | $610 |
| Monitor | free → $100 → $250 | $350 |
| **All parts** | | **$2,220** |

### What a player buys, and when

Rewards grow with difficulty, and the last challenge (Red square, $750) needs a pixel monitor ($100), so the first real decision is whether to buy the monitor early or buy speed. A typical run, solving in order, ends with the whole shop bought:

| After | Money in hand | Purchase | Left |
|---|---|---|---|
| Start | $100 | Tick 1K CPU ($40): programs at 1 kHz instead of 100 Hz | $60 |
| Two lines | $160 | Mono screen ($100): pixels for the drawing samples and the last challenge | $60 |
| Stairs | $260 | 8K RAM ($60), Tock 10K CPU ($120) | $80 |
| Add two digits | $330 | Colour screen ($250) | $80 |
| Shout | $430 | 16K RAM ($150) | $280 |
| Reverse | $780 | Pulse 100K CPU ($300), 36K RAM bank ($400) | $80 |
| Red square | $830 | Turbo 1M CPU ($800): the last part | $30 |

### How long it lasts

Estimated playing time for a student who has seen the basics of LC-3 (assumptions, not measurements):

| Challenge | Estimated time |
|---|---|
| Two lines | 5–10 min |
| Stairs | 15–25 min |
| Add two digits | 10–15 min |
| Shout | 15–25 min |
| Reverse | 20–30 min |
| Red square | 15–30 min |
| **All six** | **about 1.5–2.5 hours** |

Add 30–60 minutes for exploring the samples, the debugger and the Computer screen.

### Balance

The starting $100 and the six rewards add up to **$2,250**, and every part together costs **$2,220**, so solving every challenge buys the whole shop with $30 to spare. Rewards rise faster than tier prices (from $100 to $750, against $40 to $800 for parts), so each new challenge unlocks a bigger upgrade, and the last one pays for the Turbo 1M: the finished PC is the reward for finishing the game. `test/web/shop.test.mjs` reads both data files and fails if a later change to prices or rewards breaks this.

What is still open:

- **The CPU does not matter for challenges.** Checks run as fast as possible, so a faster CPU only makes programs on the Computer screen run faster. Challenges that must finish within a time budget at a given clock would make speed a real requirement.
- **Nothing to earn after the last challenge.** More challenges (for example course packs, below) need prices or new parts to keep spending meaningful.
- **Optional bonus goals** (fewer instructions, smaller program), paying extra once, would reward mastery without farming.

## Monetisation

### Who pays and for what

The core game stays **free on the web**: it is the funnel and the teaching tool. Revenue would come from three streams:

| Stream | Who pays | What they get | Price |
|---|---|---|---|
| Premium edition | players | a one-time purchase on itch.io or Steam: extra CPUs from the planned RISC-V line (RV32I/E/M/F/D), extra challenge packs, desktop build | about $7 |
| Course packs | universities, teachers | a licence per student seat per semester: challenge sets that follow a course, a teacher view of who solved what, export of results | $3 per seat per semester |
| Cosmetics | players | room items and monitor skins | $2–3 each |

The game already has what these need: challenges are data (`challenges.json`) checked automatically, so packs are content, not code; parts and their effects are data too, so new CPUs fit the shop; the pixel-art room has props to swap. A teacher view and accounts would be new work.

### Numbers in three scenarios (first year)

Assumptions: 1–3% of free players buy the premium edition (a typical range for free-to-try games); course packs sell to a small number of courses; store fees of 10% (itch.io) to 30% (Steam).

| | Conservative | Base | Optimistic |
|---|---|---|---|
| Players in the first year | 5,000 | 30,000 | 150,000 |
| Premium edition | 1% → 50 × $7, itch.io 10% fee ≈ **$315** | 2% → 600 × $7 = $4,200, ~20% blended fees ≈ **$3,400** | 3% → 4,500 × $7 = $31,500, Steam 30% ≈ **$22,000** |
| Course packs | 2 courses × 100 seats = 200 × $3 = **$600** | 10 × 120 = 1,200 seats × $3 = **$3,600** | 40 × 150 = 6,000 seats × $3 = **$18,000** |
| Cosmetics | 25 × $2 = **$50** | 1% of players × $3 ≈ **$900** | 1.5% of players × $3 ≈ **$6,750** |
| **Net revenue** | **≈ $1,000** | **≈ $7,900** | **≈ $47,000** |

**Costs** are close to zero: hosting is static and free (GitHub Pages); Steam charges a one-time $100 app fee. The main cost is the time to write challenge packs and, for course packs, a teacher view.

**The main lever is course packs.** One course that adopts the game brings hundreds of seats every semester, and LC-3 is the architecture of a widely used textbook (Patt and Patel's *Introduction to Computing Systems*), so its courses are a natural first market. These are estimates, not validated demand: the first step would be a free pilot with one course.

### Competitors

| Product | What it is | Difference from ASM Simulator |
|---|---|---|
| Human Resource Machine, 7 Billion Humans | puzzle games about programming an abstract worker | paid desktop games; the "assembly" is invented, so skills do not transfer to a course |
| TIS-100, Shenzhen I/O | puzzle games with invented assembly-like machines | paid desktop games; invented instruction sets |
| Turing Complete | build a computer from logic gates, then program it | paid desktop game; you design your own machine and language |
| LC3Tools, PennSim, web LC-3 simulators | LC-3 simulators used in courses | the real ISA, but tools without goals, feedback or progression; most need installing |

ASM Simulator combines the three things none of them has together: **a real, teachable instruction set** (LC-3, so the practice counts in a course), **a game loop** with goals, automatic feedback and progression, and **running in a browser** with nothing to install.
