import { test } from "node:test";
import assert from "node:assert/strict";

import { SAVE_VERSION, restore, serialize } from "../../web/save.js";
import { addMoney, buy, claimReward, newGame } from "../../web/shop.js";

const PARTS = [
  { id: "c1", kind: "cpu", name: "Slow", price: 0, requires: "" },
  { id: "c2", kind: "cpu", name: "Fast", price: 40, requires: "c1" },
  { id: "r1", kind: "ram", name: "Small", price: 0, requires: "" },
  { id: "m1", kind: "monitor", name: "Text", price: 0, requires: "" },
];

const CHALLENGES = [{ id: "hello", reward: 50 }, { id: "shout", reward: 150 }];

function played() {
  const game = newGame(PARTS);
  buy(game, PARTS, "c2");
  claimReward(game, CHALLENGES[0]);
  addMoney(game, 5);

  return game;
}

const saveOf = (fields) => JSON.stringify({ ...JSON.parse(serialize(played(), new Map(), "")), ...fields });

test("a saved game comes back as it was", () => {
  const game = played();
  const drafts = new Map([["shout", "; my attempt"]]);

  const back = restore(serialize(game, drafts, ".ORIG x3000\n.END"), PARTS, CHALLENGES);

  assert.equal(back.game.money, game.money);
  assert.deepEqual(back.game.owned, game.owned);
  assert.deepEqual(back.game.installed, { cpu: "c2", ram: "r1", monitor: "m1" });
  assert.deepEqual(back.game.solved, new Set(["hello"]));
  assert.deepEqual(back.drafts, drafts);
  assert.equal(back.source, ".ORIG x3000\n.END");
});

test("a save that breaks the rules is refused", () => {
  const bad = {
    "not JSON": "{",
    "another version": saveOf({ version: SAVE_VERSION + 1 }),
    "negative money": saveOf({ money: -1 }),
    "fractional money": saveOf({ money: 1.5 }),
    "an unknown part": saveOf({ owned: ["c1", "r1", "m1", "gpu"] }),
    "a tier without the one before": saveOf({ owned: ["r1", "m1", "c2"] }),
    "no starter": saveOf({ owned: ["c1", "r1"] }),
    "an installed part not owned": saveOf({ owned: ["c1", "r1", "m1"], installed: { cpu: "c2", ram: "r1", monitor: "m1" } }),
    "a part in the wrong slot": saveOf({ installed: { cpu: "r1", ram: "r1", monitor: "m1" } }),
    "an unknown challenge": saveOf({ solved: ["nope"] }),
  };

  for (const [name, raw] of Object.entries(bad)) {
    assert.throws(() => restore(raw, PARTS, CHALLENGES), Error, name);
  }
});

test("drafts of challenges that no longer exist are dropped, not fatal", () => {
  const back = restore(saveOf({ drafts: { hello: "a", gone: "b" }, source: 5 }), PARTS, CHALLENGES);

  assert.deepEqual(back.drafts, new Map([["hello", "a"]]));
  assert.equal(back.source, null);
});
