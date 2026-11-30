import { test } from "node:test";
import assert from "node:assert/strict";

import { StringStream } from "../../web/vendor/codemirror.js";
import { lc3 } from "../../web/lc3-syntax.js";

// Tokens of one line as [text, style] pairs, skipping whitespace and commas.
function tokens(line) {
  const stream = new StringStream(line, 4, 2);
  const state = lc3.startState();
  const out = [];

  while (!stream.eol()) {
    stream.start = stream.pos;

    const style = lc3.token(stream, state);
    if (style) out.push([stream.current(), style]);
  }

  return out;
}

test("instruction line", () => {
  assert.deepEqual(tokens("LOOP  ADD R1, R1, #-1 ; next"), [
    ["LOOP", "label"],
    ["ADD", "instruction"],
    ["R1", "register"],
    ["R1", "register"],
    ["#-1", "number"],
    ["; next", "comment"],
  ]);
});

test("numbers in every form the assembler accepts", () => {
  for (const n of ["#10", "#-5", "10", "-3", "x3000", "XfF"]) {
    assert.deepEqual(tokens(n), [[n, "number"]], n);
  }
});

test("hex-looking words are numbers, other words are labels", () => {
  assert.deepEqual(tokens("xAB xAG"), [
    ["xAB", "number"],
    ["xAG", "label"],
  ]);
});

test("case-insensitive keywords and branch flags", () => {
  assert.deepEqual(tokens("brnzp br BRpn BRnn"), [
    ["brnzp", "instruction"],
    ["br", "instruction"],
    ["BRpn", "instruction"],
    ["BRnn", "label"],
  ]);
});

test("trap aliases and registers", () => {
  assert.deepEqual(tokens("puts DRAW_PIXEL r7 R8"), [
    ["puts", "instruction"],
    ["DRAW_PIXEL", "instruction"],
    ["r7", "register"],
    ["R8", "label"],
  ]);
});

test("directives and strings with escapes", () => {
  assert.deepEqual(tokens('MSG .STRINGZ "say \\"hi\\" ; not a comment" ; comment'), [
    ["MSG", "label"],
    [".STRINGZ", "directive"],
    ['"say \\"hi\\" ; not a comment"', "string"],
    ["; comment", "comment"],
  ]);
});

test("mistakes are marked invalid", () => {
  assert.deepEqual(tokens('.WORD "open @'), [
    [".WORD", "invalid"],
    ['"open @', "invalid"],
  ]);

  assert.deepEqual(tokens("ADD @"), [
    ["ADD", "instruction"],
    ["@", "invalid"],
  ]);
});
