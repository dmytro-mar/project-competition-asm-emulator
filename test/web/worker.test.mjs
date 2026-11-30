import { test, before } from "node:test";
import assert from "node:assert/strict";

import { call, lastSnapshot, outbox, outputSince, sleep, snapshots, startWorker, waitFor } from "./harness.mjs";

const SUM_WORDS = [0xe20b, 0x2408, 0x5020, 0x6640, 0x1003, 0x1261, 0x14bf, 0x03fb, 0x3002, 0x0fff, 5, 0, 3, 7, 0xfffe, 10, 100];

let samples;

before(async () => {
  const ready = await startWorker();
  assert.match(ready.version, /^\d+\.\d+\.\d+$/);

  samples = (await call("samples")).result.samples;
});

test("hand-encoded program runs", async () => {
  assert.equal((await call("load", { origin: 0x3000, words: SUM_WORDS })).error, undefined);
  await call("watch", { start: 0x3000, count: SUM_WORDS.length });
  await call("reset");
  await call("run", { steps: 1000 });

  assert.equal(lastSnapshot().memory[11], 118);
});

test("malformed messages get error replies", async () => {
  const bad = [
    ["load", { origin: 0x3000, words: {} }],
    ["load", { origin: 0x3000, words: [70000] }],
    ["load", { origin: 0x3000, words: [1.5] }],
    ["load", { origin: -5, words: [1] }],
    ["loadObj", { data: [1, 2] }],
    ["setClock", { hz: NaN }],
    ["run", { steps: "10" }],
    ["watch", { start: 0, count: 1e6 }],
    ["input", { text: 5 }],
    ["input", { text: "é" }],
    ["input", { text: "x".repeat(5000) }],
    ["loadAsm", { source: 5 }],
    ["setBreakpoints", { addresses: 0x3000 }],
    ["setBreakpoints", { addresses: [70000] }],
    ["install", { parts: "cpu-1khz" }],
    ["install", { parts: [1, 2, 3] }],
    ["install", { parts: Array(17).fill("cpu-1khz") }],
    ["install", { parts: ["cpu-1khz", "ram-4k"] }],
    ["install", { parts: ["cpu-1khz", "ram-4k", "monitor-text", "gpu-9000"] }],
    ["bogus", {}],
  ];

  for (const [type, fields] of bad) {
    const reply = await call(type, fields);
    assert.ok(reply.error, `${type} ${JSON.stringify(fields)} should fail`);
  }

  assert.equal((await call("step")).error, undefined, "worker still answers");
});

test("loadAsm reports origin, symbols and source lines", async () => {
  const source = ".ORIG x3000\n\nLEA R0, MSG\nPUTS\nHALT\nMSG .STRINGZ \"ab\"\n.END";
  const { result } = await call("loadAsm", { source });

  assert.equal(result.origin, 0x3000);
  assert.equal(result.length, 6);
  assert.equal(result.symbols.MSG, 0x3003);
  assert.deepEqual(result.lines, [3, 4, 5, 6, 6, 6]);
});

test("assembly errors come with their lines", async () => {
  const reply = await call("loadAsm", { source: ".ORIG x3000\nADDD R1\nBR NOPE\n.END" });

  assert.deepEqual(
    reply.errors.map((e) => e.line),
    [2, 3],
  );
});

test("every sample runs to HALT through the worker", async () => {
  for (const sample of samples) {
    await call("loadAsm", { source: sample.source });
    await call("reset");

    const mark = outbox.length;
    await call("input", { text: { echo: "ok\n", paint: "ddq", bounce: "xq" }[sample.name] ?? "" });
    await call("run", { steps: 200000 });

    assert.ok(lastSnapshot().state.halted, `${sample.name} halted`);
    assert.ok(outputSince(mark).length > 0, `${sample.name} printed`);
  }
});

test("waiting for a key idles until input arrives", async () => {
  const echo = samples.find((s) => s.name === "echo");
  await call("loadAsm", { source: echo.source });
  await call("reset");
  await call("setClock", { hz: 0 });
  await call("start");
  await sleep(200);

  const idle = lastSnapshot();
  assert.ok(idle.state.waiting);

  const mark = outbox.length;
  await sleep(200);
  assert.equal(snapshots(mark).length, 0, "no snapshots while idle");

  await call("input", { text: "hi\n" });
  await sleep(200);

  assert.ok(lastSnapshot().state.halted);
  assert.equal(outputSince(mark), "hi\n\n");
});

test("snapshots carry disassembly of watched memory", async () => {
  await call("loadAsm", { source: ".ORIG x4000\nLEA R0, M\nPUTS\nHALT\nM .STRINGZ \"a\"\n.END" });
  await call("reset");
  await call("watch", { start: 0x4000, count: 4 });

  const s = lastSnapshot();
  assert.equal(s.state.pc, 0x4000);
  assert.deepEqual(s.disassembly, ["LEA R0, x4003", "PUTS", "HALT", ".FILL x0061"]);
});

test("running stops at breakpoints and continues past them", async () => {
  await call("loadAsm", { source: ".ORIG x3000\nLOOP ADD R0, R0, #1\nADD R1, R1, #1\nBR LOOP\n.END" });
  await call("reset");
  await call("setClock", { hz: 0 });
  await call("setBreakpoints", { addresses: [0x3001] });

  for (const pass of [1, 2]) {
    const mark = outbox.length;
    await call("start");
    await waitFor((m) => m.type === "state" && JSON.parse(m.snapshot).state.breakpoint && outbox.indexOf(m) >= mark);

    const { running, state } = lastSnapshot();
    assert.equal(running, false);
    assert.equal(state.pc, 0x3001);
    assert.equal(state.regs[0], pass, `pass ${pass} stopped after ${pass} loop(s)`);
  }

  await call("setBreakpoints", { addresses: [] });
});

const lastScreen = () => {
  const msg = outbox.findLast((m) => m.type === "state" && m.screen);
  return msg && new Uint16Array(msg.screen.buffer);
};

test("the screen is sent as binary when video memory changes", async () => {
  const drawing = samples.find((s) => s.name === "drawing");
  await call("loadAsm", { source: drawing.source });
  await call("reset");
  await call("run", { steps: 200000 });

  const screen = lastScreen();
  assert.equal(screen.length, 128 * 124);
  assert.equal(screen[1], 0x7fff, "the white top row, beside the corner the diagonal paints red");
  assert.equal(screen[5 * 128 + 5], 0x7c00, "a pixel of the red diagonal");
  assert.equal(screen[5 * 128 + 6], 0, "beside the diagonal");

  const mark = outbox.length;
  await call("step");
  assert.equal(outbox.slice(mark).some((m) => m.screen), false, "an unchanged screen is not sent again");

  await call("reset");
  assert.ok(lastScreen().every((w) => w === 0), "reset clears the screen");
});

test("the catalog lists every part with its effect", async () => {
  const { parts } = (await call("catalog")).result;

  assert.ok(parts.length >= 8 && parts.length <= 12, `${parts.length} parts`);
  assert.deepEqual(new Set(parts.map((p) => p.kind)), new Set(["cpu", "ram", "monitor"]));

  const cpu = parts.find((p) => p.id === "cpu-1khz");
  assert.equal(cpu.clockHz, 1000);
  assert.equal(cpu.requires, "cpu-100hz");
  assert.ok(parts.every((p) => p.description.length > 0), "every part has a description");
});

test("installed parts configure the machine", async () => {
  const { result } = await call("install", { parts: ["cpu-1khz", "ram-4k", "monitor-text"] });
  assert.deepEqual(result, { clockHz: 1000, ramWords: 4096, display: "text" });

  await call("setClock", { hz: 0 });
  assert.equal(lastSnapshot().state.clockHz, 1000, "the clock is capped at the CPU's speed");

  const tooBig = await call("loadAsm", { source: ".ORIG x3000\n.BLKW x1001\n.END" });
  assert.match(tooBig.error, /does not fit: only 4096 words/);

  await call("loadAsm", { source: ".ORIG x3000\nLDI R0, FAR\nHALT\nFAR .FILL x4000\n.END" });
  await call("reset");
  await call("run", { steps: 10 });
  assert.match(lastSnapshot().state.error, /no RAM at x4000/);

  await call("install", { parts: ["cpu-1mhz", "ram-36k", "monitor-colour"] });
  await call("setClock", { hz: 0 });
  assert.equal(lastSnapshot().state.clockHz, 1000000);
});

test("challenges are listed and checked on the installed parts", async () => {
  const { challenges } = (await call("challenges")).result;

  assert.ok(challenges.length >= 5, `${challenges.length} challenges`);
  assert.ok(challenges.every((c) => c.title && c.task && c.reward > 0 && c.starter.includes(".ORIG")));

  const twoLines = '.ORIG x3000\nLEA R0, A\nPUTS\nLD R0, NL\nOUT\nLEA R0, B\nPUTS\nHALT\nNL .FILL #10\nA .STRINGZ "Hello,"\nB .STRINGZ "World!"\n.END';
  const passed = (await call("check", { challenge: "two-lines", source: twoLines })).result;
  assert.equal(passed.passed, true);
  assert.deepEqual(passed.cases, [{ input: "", expected: "Hello,\nWorld!", got: "Hello,\nWorld!", passed: true, error: "" }]);

  const wrong = (await call("check", { challenge: "two-lines", source: twoLines.replace("#10", "#32") })).result;
  assert.equal(wrong.passed, false);
  assert.equal(wrong.cases[0].got, "Hello, World!");

  const broken = await call("check", { challenge: "two-lines", source: ".ORIG x3000\nADD R9, R0, R0\n.END" });
  assert.deepEqual(broken.errors.map((e) => e.line), [2]);

  const square = ".ORIG x3000\nHALT\n.END";
  await call("install", { parts: ["cpu-1khz", "ram-4k", "monitor-text"] });
  const onText = (await call("check", { challenge: "red-square", source: square })).result;
  assert.match(onText.cases[0].error, /needs a monitor with pixels/);

  await call("install", { parts: ["cpu-1mhz", "ram-36k", "monitor-colour"] });
  const onColour = (await call("check", { challenge: "red-square", source: square })).result;
  assert.equal(onColour.cases[0].error, "");

  for (const [challenge, source] of [["nope", twoLines], [5, twoLines], ["two-lines", 5]]) {
    assert.ok((await call("check", { challenge, source })).error, `check ${challenge} should fail`);
  }
});

test("programs load only into user RAM, never over the OS", async () => {
  for (const origin of ["x0000", "x2000", "xC000"]) {
    const reply = await call("loadAsm", { source: `.ORIG ${origin}\nHALT\n.END` });
    assert.match(reply.error, /outside user RAM/, `.ORIG ${origin}`);
  }

  const words = await call("load", { origin: 0x0020, words: [0x3000] });
  assert.match(words.error, /outside user RAM/, "raw words over the trap table");

  await call("loadAsm", { source: '.ORIG x3000\nLEA R0, M\nPUTS\nHALT\nM .STRINGZ "ok"\n.END' });
  await call("reset");

  const mark = outbox.length;
  await call("run", { steps: 1000 });

  assert.ok(lastSnapshot().state.halted && !lastSnapshot().state.error, "the OS still works after the refused loads");
  assert.equal(outputSince(mark), "ok\n");
});

test("an endless loop at full speed still pauses at once", async () => {
  await call("install", { parts: ["cpu-1mhz", "ram-36k", "monitor-colour"] });
  await call("loadAsm", { source: ".ORIG x3000\nLOOP BR LOOP\n.END" });
  await call("reset");
  await call("setClock", { hz: 1000000 });
  await call("start");
  await sleep(300);

  const asked = Date.now();
  await call("pause");
  const took = Date.now() - asked;

  assert.ok(took < 100, `pause took ${took} ms`);
  assert.equal(lastSnapshot().running, false);
  assert.ok(lastSnapshot().state.steps > 1000, "the loop really ran");
});
