// Saving progress in the browser. The game state is turned into plain JSON and back; restoring
// checks every field against the current catalog and challenges, so a save from an older version
// or one edited by hand can never put the game in a state the rules would not allow.

import { KINDS } from "./shop.js";

export const SAVE_KEY = "asm-simulator-save";
export const SAVE_VERSION = 1;

// Drafts are the player's own code; this is far above any program, but stops a runaway save.
const MAX_SOURCE = 1 << 20;

export function serialize(game, drafts, source) {
  return JSON.stringify({
    version: SAVE_VERSION,
    money: game.money,
    owned: [...game.owned],
    installed: game.installed,
    solved: [...game.solved],
    drafts: Object.fromEntries(drafts),
    source,
  });
}

const isText = (value) => typeof value === "string" && value.length <= MAX_SOURCE;

// Returns { game, drafts, source } or throws with the reason the save cannot be used.
export function restore(raw, parts, challenges) {
  const data = JSON.parse(raw);

  if (data?.version !== SAVE_VERSION) throw new Error(`save version ${data?.version} is not ${SAVE_VERSION}`);
  if (!Number.isSafeInteger(data.money) || data.money < 0) throw new Error(`money ${data.money} is not a whole amount`);

  const byID = new Map(parts.map((p) => [p.id, p]));
  const owned = new Set(data.owned);

  for (const id of owned) {
    const part = byID.get(id);
    if (!part) throw new Error(`unknown part ${id}`);
    if (part.requires && !owned.has(part.requires)) throw new Error(`${id} is owned without ${part.requires}`);
  }

  for (const starter of parts.filter((p) => !p.requires)) {
    if (!owned.has(starter.id)) throw new Error(`starter ${starter.id} is missing`);
  }

  const installed = {};

  for (const kind of KINDS) {
    const id = data.installed?.[kind];
    if (!owned.has(id) || byID.get(id).kind !== kind) throw new Error(`installed ${kind} ${id} is not an owned ${kind}`);

    installed[kind] = id;
  }

  const known = new Set(challenges.map((c) => c.id));
  const solved = new Set(data.solved);

  for (const id of solved) {
    if (!known.has(id)) throw new Error(`unknown challenge ${id}`);
  }

  const drafts = new Map(Object.entries(data.drafts ?? {}).filter(([id, text]) => known.has(id) && isText(text)));
  const source = isText(data.source) ? data.source : null;

  return { game: { money: data.money, owned, installed, solved }, drafts, source };
}

// Storage can be missing or refuse writes (private windows, full quota, blocked site data); the
// game then simply runs without saving.
export function readSave() {
  try {
    return localStorage.getItem(SAVE_KEY);
  } catch {
    return null;
  }
}

export function writeSave(text) {
  try {
    localStorage.setItem(SAVE_KEY, text);
    return true;
  } catch {
    return false;
  }
}

export function clearSave() {
  try {
    localStorage.removeItem(SAVE_KEY);
  } catch {
    // Nothing was saved, so there is nothing to clear.
  }
}
