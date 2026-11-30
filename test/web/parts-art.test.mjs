import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

import { COIN, PART_SPRITES } from "../../web/parts-art.js";
import { PALETTE } from "../../web/sprite.js";

const catalog = JSON.parse(readFileSync(new URL("../../internal/catalog/catalog.json", import.meta.url), "utf8"));
const ids = catalog.parts.map((p) => p.id);

test("every part in the catalog has a picture, and every picture a part", () => {
  assert.deepEqual(Object.keys(PART_SPRITES).sort(), [...ids].sort());
});

test("pictures fit the shop's 24x24 box and use only the palette", () => {
  for (const [name, rows] of Object.entries({ ...PART_SPRITES, coin: COIN })) {
    assert.ok(rows.length > 0 && rows.length <= 24, `${name} is ${rows.length} rows tall`);

    for (const row of rows) {
      assert.equal(row.length, rows[0].length, `${name} has rows of different widths`);
      assert.ok(row.length <= 24, `${name} is ${row.length} wide`);

      for (const ch of row) assert.ok(ch === "." || ch in PALETTE, `${name} uses "${ch}"`);
    }
  }
});
