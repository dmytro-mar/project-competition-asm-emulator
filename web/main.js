"use strict";

const SELF_LOOP = 0x0fff;
const FLAGS = [[4, "N"], [2, "Z"], [1, "P"]];

const hex = (n) => "x" + n.toString(16).toUpperCase().padStart(4, "0");

function describe(snapshot) {
  const { state, memory, memoryStart } = snapshot;

  if (state.error) return `Stopped: ${state.error}`;
  if (state.halted) return "Halted";
  if (memory[state.pc - memoryStart] === SELF_LOOP) return "Looping at END";
  if (snapshot.running) return "Running";

  return "Ready";
}

function render(snapshot) {
  const { state, memory, memoryStart } = snapshot;
  const flags = FLAGS.map(([bit, name]) => (state.status & bit ? name : "-")).join("");
  const regs = state.regs.map((v, i) => `R${i} ${hex(v)}  ${String(v).padStart(5)}`);

  document.getElementById("status").textContent =
    `${describe(snapshot)} · ${state.steps} instructions · ${state.cycles} cycles`;

  document.getElementById("registers").textContent =
    [...regs, `PC ${hex(state.pc)}`, `NZP ${flags}`].join("\n");

  document.getElementById("memory").textContent = memory
    .map((w, i) => `${memoryStart + i === state.pc ? ">" : " "} ${hex(memoryStart + i)}  ${hex(w)}`)
    .join("\n");

  document.getElementById("start").textContent = snapshot.running ? "Pause" : "Start";
}

function showError(err) {
  document.getElementById("error").textContent = String(err.message ?? err);
}

async function setup(emulator) {
  document.getElementById("version").textContent = emulator.version;

  const clock = document.getElementById("clock");
  const source = document.getElementById("source");
  let latest = null;
  let framePending = false;

  // Snapshots can arrive faster than the screen refreshes, so only the newest one is drawn.
  emulator.onState((snapshot) => {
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
    await emulator.watch(origin, length);

    document.getElementById("assembled").textContent = `Assembled ${length} words at ${hex(origin)}`;
  };

  document.getElementById("assemble").addEventListener("click", command(assemble));

  const actions = {
    step: () => emulator.step(),
    run: () => emulator.run(100),
    reset: () => emulator.reset(),
  };

  for (const [id, action] of Object.entries(actions)) {
    document.getElementById(id).addEventListener("click", command(action));
  }

  await emulator.setClock(Number(clock.value));
  await assemble();
}

createEmulator()
  .then(setup)
  .catch((err) => {
    document.getElementById("version").textContent = `failed to load: ${err.message ?? err}`;
  });
