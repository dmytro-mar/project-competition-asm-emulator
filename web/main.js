import { renderChallenges, renderResults } from "./challenges.js";
import { createEditor } from "./editor.js";
import { createRoom } from "./room.js";
import { SAVE_KEY, clearSave, readSave, restore, serialize, writeSave } from "./save.js";
import { addMoney, buy, claimReward, hertz, install, installedIds, newGame, renderMoney, renderShop } from "./shop.js";

const SELF_LOOP = 0x0fff;
const USER_START = 0x3000;
const SCREEN_WIDTH = 128;
const SCREEN_HEIGHT = 124;

// Older output is dropped from the page so an endless print loop cannot grow it without bound.
const CONSOLE_LIMIT = 20000;
const FLAGS = [[4, "N"], [2, "Z"], [1, "P"]];

// Above this speed many instructions run between two frames, so a highlighted line would only
// show wherever the PC happened to be and jump around at random.
const FOLLOW_HZ = 100;

// Enough rows to see around an address; the program itself is shown whole after assembling.
const MEMORY_ROWS = 64;

// The clock speeds offered; only those up to the installed CPU's speed are listed.
const CLOCK_SPEEDS = [10, 100, 1000, 10000, 100000, 1000000];
const DEFAULT_HZ = 1000;

// Typing saves once the player pauses, rather than on every key.
const SAVE_DELAY_MS = 500;

const hex = (n) => "x" + n.toString(16).toUpperCase().padStart(4, "0");

// Accepts the forms the assembler does for an address: x3000, 0x3000 or plain hex digits.
function parseAddress(text) {
  const digits = text.trim().replace(/^0?x/i, "");
  if (!/^[0-9a-f]{1,4}$/i.test(digits)) return null;

  return parseInt(digits, 16);
}

function describe(snapshot, editor) {
  const { state, memory, memoryStart } = snapshot;

  if (state.error) return `Stopped: ${state.error}`;
  if (state.halted) return "Halted";
  if (state.breakpoint) {
    const line = editor.lineOf(state.pc);
    return line === null ? `Stopped at breakpoint ${hex(state.pc)}` : `Stopped at breakpoint (line ${line})`;
  }

  if (memory[state.pc - memoryStart] === SELF_LOOP) return "Looping at END";
  if (snapshot.running && state.waiting) return "Waiting for a key";
  if (snapshot.running && state.pc < USER_START) return "Running (in an OS routine)";
  if (snapshot.running) return "Running";

  return "Ready";
}

function render(snapshot, editor) {
  const { state, memory, memoryStart, disassembly = [] } = snapshot;
  const flags = FLAGS.map(([bit, name]) => (state.status & bit ? name : "-")).join("");
  const regs = state.regs.map((v, i) => `R${i} ${hex(v)}  ${String(v).padStart(5)}`);

  document.getElementById("status").textContent =
    `${describe(snapshot, editor)} · ${state.steps} instructions · ${state.cycles} cycles`;

  document.getElementById("registers").textContent =
    [...regs, `PC ${hex(state.pc)}`, `NZP ${flags}`].join("\n");

  document.getElementById("memory").textContent = memory
    .map((w, i) => `${memoryStart + i === state.pc ? ">" : " "} ${hex(memoryStart + i)}  ${hex(w)}  ${disassembly[i] ?? ""}`)
    .join("\n");

  document.getElementById("start").textContent = snapshot.running ? "Pause" : "Run";
}

// The monitor shows the newest lines like a terminal, so it stays scrolled to the bottom.
function appendOutput(text) {
  const screen = document.getElementById("console");
  screen.textContent = (screen.textContent + text).slice(-CONSOLE_LIMIT);
  screen.scrollTop = screen.scrollHeight;
}

function clearOutput() {
  document.getElementById("console").textContent = "";
}

function showError(err) {
  document.getElementById("error").textContent = String(err.message ?? err);
}

function setupRoom() {
  const keyboard = document.querySelector(".keyboard");

  // The room ends where the keyboard field, the gap above it and the page padding begin.
  const below = () => {
    const gap = parseFloat(getComputedStyle(keyboard.parentElement).rowGap) || 0;
    const padding = parseFloat(getComputedStyle(document.body).paddingBottom) || 0;

    return keyboard.offsetHeight + gap + padding;
  };

  return createRoom(document.getElementById("room"), document.getElementById("console"), { below, watch: [keyboard] });
}

const room = setupRoom();

// Switching screens only hides the other one; the emulator keeps running behind it.
function setupTabs() {
  const tabs = [...document.querySelectorAll(".tab")];

  for (const tab of tabs) {
    tab.addEventListener("click", () => {
      for (const other of tabs) {
        const selected = other === tab;
        other.setAttribute("aria-selected", String(selected));
        document.getElementById(other.getAttribute("aria-controls")).hidden = !selected;
      }

      if (tab.id !== "tab-computer") return;

      room.render();
      document.getElementById("keys").focus({ preventScroll: true });
    });
  }
}

async function setup(emulator) {
  document.getElementById("version").textContent = emulator.version;

  const clock = document.getElementById("clock");
  const sample = document.getElementById("sample");
  let latest = null;
  let framePending = false;
  let shownPC = null;

  // Snapshots can arrive faster than the screen refreshes, so only the newest one is drawn.
  // Output is the exception: each snapshot carries only new text, so none may be skipped.
  let newScreen = null;

  emulator.onState((snapshot) => {
    if (snapshot.output) appendOutput(snapshot.output);
    if (snapshot.screen) newScreen = snapshot.screen;

    latest = snapshot;
    if (framePending) return;

    framePending = true;
    requestAnimationFrame(() => {
      framePending = false;
      render(latest, editor);

      if (newScreen) {
        room.drawScreen(newScreen, SCREEN_WIDTH, SCREEN_HEIGHT);
        document.getElementById("room").classList.toggle("graphics", newScreen.some((w) => w !== 0));
        newScreen = null;
      }

      // The source follows the PC while it can be followed; while paused it also scrolls there, but
      // only when the PC moved, so a paused program never pulls the view away from what is read.
      const { running, state } = latest;
      const followable = !running || (state.clockHz > 0 && state.clockHz <= FOLLOW_HZ);
      const moved = state.pc !== shownPC;

      shownPC = state.pc;
      editor.showPC(followable ? state.pc : null, { scroll: moved && !running });
    });
  });

  const command = (action) => () => {
    showError("");
    action().catch(showError);
  };

  document.getElementById("start").addEventListener(
    "click",
    command(() => (latest?.running ? emulator.pause() : emulator.start())),
  );

  clock.addEventListener("change", command(() => emulator.setClock(Number(clock.value))));

  const errorList = document.getElementById("asm-errors");
  const assembled = document.getElementById("assembled");

  const showAssemblyErrors = (errors) => {
    editor.showErrors(errors);

    errorList.replaceChildren(
      ...errors.map(({ line, message }) => {
        const item = document.createElement("button");
        item.type = "button";
        item.textContent = `line ${line}: ${message}`;
        item.addEventListener("click", () => editor.goToLine(line));

        return item;
      }),
    );
  };

  const assemble = async () => {
    let result;

    try {
      result = await emulator.loadAsm(editor.source);
    } catch (err) {
      // Assembled source can still fail to load, for example when it does not fit the installed RAM.
      if (!err.errors?.length) {
        assembled.textContent = "nothing loaded";
        throw err;
      }

      showAssemblyErrors(err.errors);
      assembled.textContent = `${err.errors.length} error${err.errors.length === 1 ? "" : "s"}, nothing loaded`;

      return false;
    }

    showAssemblyErrors([]);

    const { origin, length, lines } = result;

    editor.setProgram(origin, lines);
    await emulator.reset();
    clearOutput();
    await emulator.watch(origin, length);
    address.value = hex(origin);

    assembled.textContent = `Assembled ${length} words at ${hex(origin)}`;

    return true;
  };

  // Saving needs the game, which is only loaded later; until then edits have nothing to save.
  let onEdit = () => {};

  const editor = createEditor(document.getElementById("editor"), {
    onAssemble: command(assemble),
    onBreakpoints: (addresses) => command(() => emulator.setBreakpoints(addresses))(),
    onChange: () => onEdit(),
  });

  const address = document.getElementById("address");

  const showMemory = (start) => {
    address.value = hex(start);
    return emulator.watch(start, MEMORY_ROWS);
  };

  const goToAddress = command(async () => {
    const start = parseAddress(address.value);
    if (start === null) throw new Error(`"${address.value}" is not an address; use hex like x3000`);

    await showMemory(start);
  });

  document.getElementById("memory-at").addEventListener("submit", (event) => {
    event.preventDefault();
    goToAddress();
  });

  document.getElementById("go-pc").addEventListener("click", command(() => showMemory(latest?.state.pc ?? USER_START)));

  // A handle for the browser console and for the page tests in test/web.
  window.asmSimulator = { editor, emulator, room };

  document.getElementById("assemble").addEventListener("click", command(assemble));

  const actions = {
    step: () => emulator.step(),
    reset: () => emulator.reset().then(clearOutput),
  };

  for (const [id, action] of Object.entries(actions)) {
    document.getElementById(id).addEventListener("click", command(action));
  }

  // Typed text is sent and the field emptied right away, so it acts as a keyboard rather than a text box.
  // The input event is used instead of keydown because phone keyboards report most keys as "Unidentified".
  const keys = document.getElementById("keys");

  keys.addEventListener("input", () => {
    const text = keys.value;
    keys.value = "";

    if (text) command(() => emulator.input(text))();
  });

  const log = document.getElementById("log");

  log.addEventListener("click", () => {
    const show = log.getAttribute("aria-pressed") !== "true";

    log.setAttribute("aria-pressed", String(show));
    document.getElementById("room").classList.toggle("show-log", show);
  });

  keys.addEventListener("keydown", (event) => {
    if (event.key !== "Enter") return;

    event.preventDefault();
    command(() => emulator.input("\n"))();
  });

  const samples = await emulator.samples();

  for (const { name, title } of samples) {
    sample.add(new Option(title, name));
  }

  sample.addEventListener(
    "change",
    command(() => {
      editor.source = samples.find((s) => s.name === sample.value).source;
      return assemble();
    }),
  );

  const parts = await emulator.catalog();
  const challenges = await emulator.challenges();

  let game = newGame(parts);
  let drafts = new Map();
  let source = samples[0].source;
  let notice = "";

  const saved = readSave();

  if (saved) {
    try {
      ({ game, drafts, source } = restore(saved, parts, challenges));
      source ??= samples[0].source;
    } catch (err) {
      notice = `Saved progress could not be read (${err.message}), so the game starts fresh.`;
    }
  }

  editor.source = source;

  const shopList = document.getElementById("shop-parts");

  const showClockOptions = (maxHz) => {
    const wanted = Number(clock.value) || DEFAULT_HZ;
    const allowed = CLOCK_SPEEDS.filter((hz) => hz <= maxHz);

    clock.replaceChildren(...allowed.map((hz) => new Option(hertz(hz), hz)));
    clock.value = String(allowed.includes(wanted) ? wanted : allowed.at(-1));
  };

  const installParts = async () => {
    const ids = installedIds(game);
    const [cpu, , monitor] = ids.map((id) => parts.find((p) => p.id === id));

    await emulator.install(ids);

    showClockOptions(cpu.clockHz);
    await emulator.setClock(Number(clock.value));
    document.getElementById("room").classList.toggle("text-display", monitor.display === "text");
  };

  // The open challenge's draft is the editor itself, so it is saved from there.
  let active = null;
  let saveTimer = null;
  let resetting = false;
  let replaced = false;

  const saveProgress = () => {
    clearTimeout(saveTimer);
    if (resetting || replaced) return;

    const all = new Map(drafts);
    if (active) all.set(active.id, editor.source);

    writeSave(serialize(game, all, editor.source));
  };

  onEdit = () => {
    clearTimeout(saveTimer);
    saveTimer = setTimeout(saveProgress, SAVE_DELAY_MS);
  };

  const showGame = () => {
    renderMoney(document.getElementById("money"), game);
    renderShop(shopList, game, parts, onShopAction);
    saveProgress();
  };

  // The game state changes first and the emulator follows; if it refused the build, the error shows
  // like any other, and the shop still reflects what the player paid for.
  function onShopAction(action, id) {
    command(async () => {
      if (action === "buy") buy(game, parts, id);
      else install(game, parts, id);

      showGame();
      await installParts();
    })();
  }

  // The pictures are drawn at the display's scaling, which changes when the window moves screens.
  window.addEventListener("resize", showGame);

  const challengeList = document.getElementById("challenge-list");
  const bar = document.getElementById("challenge-bar");
  const results = document.getElementById("check-results");

  const showChallenges = () => renderChallenges(challengeList, challenges, game, startChallenge);

  const leaveChallenge = () => {
    if (active) drafts.set(active.id, editor.source);

    active = null;
    bar.hidden = true;
    results.replaceChildren();
    saveProgress();
  };

  function startChallenge(challenge) {
    leaveChallenge();
    active = challenge;

    document.getElementById("challenge-title").textContent = `Challenge: ${challenge.title} · $${challenge.reward}`;
    bar.hidden = false;
    editor.source = drafts.get(challenge.id) ?? challenge.starter;

    document.getElementById("tab-workbench").click();
    command(assemble)();
  }

  // Assembling first marks any errors in the editor and loads the program for the debugger, so a
  // failing case can be stepped through right away.
  // The player can leave or open another challenge while a check runs, so the reward goes to the
  // challenge that was checked, and its results are only shown while that one is still open.
  const check = async () => {
    const challenge = active;
    const source = editor.source;

    results.replaceChildren();
    if (!(await assemble())) return;

    const report = await emulator.check(challenge.id, source);
    const paid = report.passed ? claimReward(game, challenge) : 0;

    if (active === challenge) renderResults(results, report, paid);

    showGame();
    showChallenges();
  };

  document.getElementById("check").addEventListener("click", command(check));
  document.getElementById("leave").addEventListener("click", leaveChallenge);

  // Page tests need more money than the rewards pay out, to reach the top parts quickly.
  window.asmSimulator.giveMoney = (amount) => {
    addMoney(game, amount);
    showGame();
  };

  document.getElementById("reset-progress").addEventListener("click", () => {
    if (!window.confirm("Delete all progress: money, parts, solved challenges and saved code?")) return;

    resetting = true;
    clearSave();
    window.location.reload();
  });

  // Each tab holds its own copy of the game, so once another tab saves or resets, anything this
  // tab wrote would bring back stale progress over it; it stops saving and asks for a reload.
  window.addEventListener("storage", (event) => {
    if (event.key !== SAVE_KEY && event.key !== null) return;

    replaced = true;
    clearTimeout(saveTimer);
    document.getElementById("save-notice").textContent =
      "The game was changed in another tab, so this tab no longer saves. Reload the page to continue here.";
  });

  // A save would be lost on reload if typing had not paused long enough to write it yet.
  window.addEventListener("pagehide", saveProgress);

  showChallenges();
  showGame();
  await installParts();
  await assemble();
  showError(notice);
}

setupTabs();

window
  .createEmulator()
  .then(setup)
  .catch((err) => {
    document.getElementById("version").textContent = `failed to load: ${err.message ?? err}`;
  });
