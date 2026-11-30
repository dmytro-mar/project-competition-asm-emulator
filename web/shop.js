// The player's parts: money, what they own and what is installed. The game state is plain data
// and the rules are plain functions, so they run (and are tested) without a page; renderShop only
// draws them.

export const KINDS = ["cpu", "ram", "monitor"];

const KIND_TITLES = { cpu: "CPUs", ram: "RAM", monitor: "Monitors" };
const DISPLAY_NAMES = { text: "text only", mono: "mono pixels", colour: "colour pixels" };

export const hertz = (hz) => (hz >= 1e6 ? `${hz / 1e6} MHz` : hz >= 1000 ? `${hz / 1000} kHz` : `${hz} Hz`);

export function effect(part) {
  if (part.kind === "cpu") return hertz(part.clockHz);
  if (part.kind === "ram") return `${part.words} words`;

  return DISPLAY_NAMES[part.display];
}

// A new player starts with the free starter of each kind installed and no money.
export function newGame(parts) {
  const installed = {};

  for (const kind of KINDS) {
    installed[kind] = parts.find((p) => p.kind === kind && !p.requires).id;
  }

  return { money: 0, owned: new Set(Object.values(installed)), installed };
}

export function addMoney(game, amount) {
  game.money += amount;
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

// onAction(action, id) is called with "buy" or "install" when a part's button is pressed.
export function renderShop(container, game, parts, onAction) {
  const sections = KINDS.map((kind) => {
    const section = document.createElement("section");
    section.className = "shop-kind";

    const title = document.createElement("h3");
    title.textContent = KIND_TITLES[kind];
    section.append(title);

    for (const part of parts.filter((p) => p.kind === kind)) {
      section.append(partRow(game, parts, part, onAction));
    }

    return section;
  });

  container.replaceChildren(...sections);
}

function partRow(game, parts, part, onAction) {
  const row = document.createElement("div");
  row.className = "shop-part";
  row.dataset.part = part.id;

  const name = document.createElement("span");
  name.textContent = part.name;

  const what = document.createElement("span");
  what.className = "muted";
  what.textContent = effect(part);

  row.append(name, what, partAction(game, parts, part, onAction));

  return row;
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

  if (part.requires && !game.owned.has(part.requires)) {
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
