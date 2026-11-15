"use strict";

const SELF_LOOP = 0x0fff;
const USER_START = 0x3000;

// Older output is dropped from the page so an endless print loop cannot grow it without bound.
const CONSOLE_LIMIT = 20000;
const FLAGS = [[4, "N"], [2, "Z"], [1, "P"]];

const hex = (n) => "x" + n.toString(16).toUpperCase().padStart(4, "0");

function describe(snapshot) {
  const { state, memory, memoryStart } = snapshot;

  if (state.error) return `Stopped: ${state.error}`;
  if (state.halted) return "Halted";
  if (memory[state.pc - memoryStart] === SELF_LOOP) return "Looping at END";
  if (snapshot.running && state.waiting) return "Waiting for a key";
  if (snapshot.running && state.pc < USER_START) return "Running (in an OS routine)";
  if (snapshot.running) return "Running";

  return "Ready";
}

function render(snapshot) {
  const { state, memory, memoryStart, disassembly = [] } = snapshot;
  const flags = FLAGS.map(([bit, name]) => (state.status & bit ? name : "-")).join("");
  const regs = state.regs.map((v, i) => `R${i} ${hex(v)}  ${String(v).padStart(5)}`);

  document.getElementById("status").textContent =
    `${describe(snapshot)} · ${state.steps} instructions · ${state.cycles} cycles`;

  document.getElementById("registers").textContent =
    [...regs, `PC ${hex(state.pc)}`, `NZP ${flags}`].join("\n");

  document.getElementById("memory").textContent = memory
    .map((w, i) => `${memoryStart + i === state.pc ? ">" : " "} ${hex(memoryStart + i)}  ${hex(w)}  ${disassembly[i] ?? ""}`)
    .join("\n");

  document.getElementById("start").textContent = snapshot.running ? "Pause" : "Start";
}

function appendOutput(text) {
  const screen = document.getElementById("console");
  screen.textContent = (screen.textContent + text).slice(-CONSOLE_LIMIT);
}

function clearOutput() {
  document.getElementById("console").textContent = "";
}

function showError(err) {
  document.getElementById("error").textContent = String(err.message ?? err);
}

async function setup(emulator) {
  document.getElementById("version").textContent = emulator.version;

  const clock = document.getElementById("clock");
  const source = document.getElementById("source");
  const sample = document.getElementById("sample");
  let latest = null;
  let framePending = false;

  // Snapshots can arrive faster than the screen refreshes, so only the newest one is drawn.
  // Output is the exception: each snapshot carries only new text, so none may be skipped.
  emulator.onState((snapshot) => {
    if (snapshot.output) appendOutput(snapshot.output);

    latest = snapshot;
    if (framePending) return;

    framePending = true;
    requestAnimationFrame(() => {
      framePending = false;
      render(latest);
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

  const assemble = async () => {
    const { origin, length } = await emulator.loadAsm(source.value);

    await emulator.reset();
    clearOutput();
    await emulator.watch(origin, length);

    document.getElementById("assembled").textContent = `Assembled ${length} words at ${hex(origin)}`;
  };

  document.getElementById("assemble").addEventListener("click", command(assemble));

  const actions = {
    step: () => emulator.step(),
    run: () => emulator.run(100),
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
      source.value = samples.find((s) => s.name === sample.value).source;
      return assemble();
    }),
  );

  source.value = samples[0].source;

  await emulator.setClock(Number(clock.value));
  await assemble();
}

createEmulator()
  .then(setup)
  .catch((err) => {
    document.getElementById("version").textContent = `failed to load: ${err.message ?? err}`;
  });
