import { readFileSync } from "node:fs";
import { test } from "node:test";
import assert from "node:assert/strict";

import { STARTING_MONEY, addMoney, buy, buyBlocker, claimReward, effect, install, installedIds, newGame } from "../../web/shop.js";

const PARTS = [
  { id: "c1", kind: "cpu", name: "Slow", price: 0, requires: "", clockHz: 100 },
  { id: "c2", kind: "cpu", name: "Fast", price: 40, requires: "c1", clockHz: 1000 },
  { id: "c3", kind: "cpu", name: "Faster", price: 100, requires: "c2", clockHz: 1000000 },
  { id: "r1", kind: "ram", name: "Small", price: 0, requires: "", words: 4096 },
  { id: "m1", kind: "monitor", name: "Text", price: 0, requires: "", display: "text" },
  { id: "m2", kind: "monitor", name: "Colour", price: 50, requires: "m1", display: "colour" },
];

// The other rules are easier to follow from zero.
const broke = () => Object.assign(newGame(PARTS), { money: 0 });

test("a new game has the starters installed and some money", () => {
  const game = newGame(PARTS);

  assert.equal(game.money, STARTING_MONEY);
  assert.deepEqual(installedIds(game), ["c1", "r1", "m1"]);
  assert.deepEqual([...game.owned].sort(), ["c1", "m1", "r1"]);
});

test("buying takes the money and installs the part", () => {
  const game = broke();
  addMoney(game, 100);

  buy(game, PARTS, "c2");

  assert.equal(game.money, 60);
  assert.ok(game.owned.has("c2"));
  assert.deepEqual(installedIds(game), ["c2", "r1", "m1"]);
});

test("a part needs enough money and the tier before it", () => {
  const game = broke();

  assert.equal(buyBlocker(game, PARTS, "c2"), "needs $40 more");
  assert.equal(buyBlocker(game, PARTS, "c3"), "needs Fast");
  assert.equal(buyBlocker(game, PARTS, "c1"), "already owned");
  assert.throws(() => buy(game, PARTS, "c2"), /cannot buy Fast: needs \$40 more/);

  addMoney(game, 1000);
  assert.throws(() => buy(game, PARTS, "c3"), /needs Fast/);
  assert.equal(game.money, 1000, "a refused purchase costs nothing");

  buy(game, PARTS, "c2");
  assert.equal(buyBlocker(game, PARTS, "c3"), null);
});

test("owned parts can be swapped back for free", () => {
  const game = broke();
  addMoney(game, 40);
  buy(game, PARTS, "c2");

  install(game, PARTS, "c1");

  assert.deepEqual(installedIds(game), ["c1", "r1", "m1"]);
  assert.equal(game.money, 0);
  assert.throws(() => install(game, PARTS, "m2"), /Colour is not owned/);
});

test("each part describes its effect", () => {
  assert.deepEqual(
    PARTS.map(effect),
    ["100 Hz", "1 kHz", "1 MHz", "4K words", "text only", "colour pixels"],
  );
});

test("a challenge pays its reward only once", () => {
  const game = broke();
  const twoLines = { id: "two-lines", reward: 50 };

  assert.equal(claimReward(game, twoLines), 50);
  assert.equal(claimReward(game, twoLines), 0);
  assert.equal(claimReward(game, { id: "shout", reward: 150 }), 150);

  assert.equal(game.money, 200);
  assert.deepEqual([...game.solved], ["two-lines", "shout"]);
});

test("solving every challenge pays for every part", () => {
  const read = (path) => JSON.parse(readFileSync(new URL(path, import.meta.url), "utf8"));
  const parts = read("../../internal/catalog/catalog.json").parts;
  const challenges = read("../../internal/challenge/challenges.json").challenges;

  const earned = STARTING_MONEY + challenges.reduce((sum, c) => sum + c.reward, 0);
  const shop = parts.reduce((sum, p) => sum + p.price, 0);

  assert.ok(earned >= shop, `$${earned} from the start and all challenges, $${shop} for every part`);
});
