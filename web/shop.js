// The player's parts: money, what they own and what is installed. The game state is plain data
// and the rules are plain functions, so they run (and are tested) without a page; renderShop only
// draws them.

import { COIN, PART_SPRITES } from "./parts-art.js";
import { spriteCanvas } from "./sprite.js";

export const KINDS = ["cpu", "ram", "monitor"];

const KIND_TITLES = { cpu: "CPUs", ram: "RAM", monitor: "Monitors" };
const DISPLAY_NAMES = { text: "text only", mono: "mono pixels", colour: "colour pixels" };

export const hertz = (hz) => (hz >= 1e6 ? `${hz / 1e6} MHz` : hz >= 1000 ? `${hz / 1000} kHz` : `${hz} Hz`);

export function effect(part) {
  if (part.kind === "cpu") return hertz(part.clockHz);
  if (part.kind === "ram") return `${part.words / 1024}K words`;

  return DISPLAY_NAMES[part.display];
}

// Enough for a first upgrade, so the shop means something before the first challenge is solved.
export const STARTING_MONEY = 100;

// A new player starts with the free starter of each kind installed and nothing solved.
export function newGame(parts) {
  const installed = {};

  for (const kind of KINDS) {
    installed[kind] = parts.find((p) => p.kind === kind && !p.requires).id;
  }

  return { money: STARTING_MONEY, owned: new Set(Object.values(installed)), installed, solved: new Set() };
}

export function addMoney(game, amount) {
  game.money += amount;
}

// A challenge pays only the first time it is solved; returns what was paid.
export function claimReward(game, challenge) {
  if (game.solved.has(challenge.id)) return 0;

  game.solved.add(challenge.id);
  game.money += challenge.reward;

  return challenge.reward;
}

const find = (parts, id) => {
  const part = parts.find((p) => p.id === id);
  if (!part) throw new Error(`unknown part ${id}`);

  return part;
};

// Why a part cannot be bought, or null when it can.
export function buyBlocker(game, parts, id) {
  const part = find(parts, id);

  if (game.owned.has(id)) return "already owned";
  if (part.requires && !game.owned.has(part.requires)) return `needs ${find(parts, part.requires).name}`;
  if (game.money < part.price) return `needs $${part.price - game.money} more`;

  return null;
}

// Buying installs the part right away, since a new part is almost always wanted in the PC.
export function buy(game, parts, id) {
  const blocker = buyBlocker(game, parts, id);
  if (blocker) throw new Error(`cannot buy ${find(parts, id).name}: ${blocker}`);

  const part = find(parts, id);

  game.money -= part.price;
  game.owned.add(id);
  game.installed[part.kind] = id;
}

export function install(game, parts, id) {
  const part = find(parts, id);
  if (!game.owned.has(id)) throw new Error(`${part.name} is not owned`);

  game.installed[part.kind] = id;
}

export const installedIds = (game) => KINDS.map((kind) => game.installed[kind]);

export function renderMoney(element, game) {
  element.replaceChildren(spriteCanvas(COIN, 1), ` ${game.money}`);
}

// onAction(action, id) is called with "buy" or "install" when a part's button is pressed.
export function renderShop(container, game, parts, onAction) {
  const sections = KINDS.map((kind) => {
    const section = document.createElement("section");
    section.className = "shop-kind";

    const title = document.createElement("h3");
    title.textContent = KIND_TITLES[kind];

    const cards = document.createElement("div");
    cards.className = "shop-cards";
    cards.append(...parts.filter((p) => p.kind === kind).map((part) => partCard(game, parts, part, onAction)));

    section.append(title, cards);

    return section;
  });

  container.replaceChildren(...sections);
}

const ART_BOX = [24, 24];

const isLocked = (game, part) => Boolean(part.requires) && !game.owned.has(part.requires);

// A locked part shows only its outline, so the next tier stays a surprise until it can be bought.
const silhouette = (rows) => rows.map((row) => row.replace(/[^.]/g, "4"));

function partCard(game, parts, part, onAction) {
  const card = document.createElement("article");
  card.className = "shop-card";
  card.dataset.part = part.id;
  card.classList.toggle("installed", game.installed[part.kind] === part.id);
  card.classList.toggle("locked", isLocked(game, part));

  const rows = PART_SPRITES[part.id] ?? [];
  const art = spriteCanvas(isLocked(game, part) ? silhouette(rows) : rows, 2, ART_BOX);
  art.className = "shop-art";

  const name = document.createElement("h4");
  name.textContent = part.name;

  const what = document.createElement("span");
  what.className = "muted";
  what.textContent = effect(part);

  const description = document.createElement("p");
  description.className = "shop-description";
  description.textContent = part.description;

  const action = document.createElement("div");
  action.className = "shop-action";
  action.append(partAction(game, parts, part, onAction));

  card.append(art, name, what, description, action);

  return card;
}
function partAction(game, parts, part, onAction) {
  if (game.installed[part.kind] === part.id) {
    const tag = document.createElement("span");
    tag.className = "shop-installed";
    tag.textContent = "Installed";

    return tag;
  }

  const button = document.createElement("button");
  button.type = "button";

  if (game.owned.has(part.id)) {
    button.textContent = "Install";
    button.dataset.install = part.id;
    button.addEventListener("click", () => onAction("install", part.id));

    return button;
  }

  const blocker = buyBlocker(game, parts, part.id);

  if (isLocked(game, part)) {
    const locked = document.createElement("span");
    locked.className = "muted";
    locked.textContent = blocker;

    return locked;
  }

  button.textContent = `Buy $${part.price}`;
  button.dataset.buy = part.id;
  button.disabled = blocker !== null;
  if (blocker) button.title = blocker;
  button.addEventListener("click", () => onAction("buy", part.id));

  return button;
}
