// Pixel art shared by the room and the shop: sprites are rows of palette keys, "." is transparent.

export const PALETTE = {
  0: "#f7f0f5",
  1: "#decbb7",
  2: "#8f857d",
  3: "#5c5552",
  4: "#433633",
  // Muted accents, used only by props, so the cactus reads as a cactus.
  g: "#8a9471",
  G: "#5f6a50",
  r: "#9a5a4c",
  y: "#d9bf7a",
  a: "#b07a4a",
};

export const colour = (ch) => PALETTE[ch];

export const spriteSize = (rows) => [Math.max(...rows.map((r) => r.length)), rows.length];

// Sprites get a one-device-pixel dark outline, so they stay visible on a background of the same
// colour (the desk, a shop card).
export function sprite(ctx, rows, x, y, scale) {
  ctx.fillStyle = colour("4");

  rows.forEach((row, dy) => {
    [...row].forEach((ch, dx) => {
      if (ch !== ".") ctx.fillRect(x + dx * scale - 1, y + dy * scale - 1, scale + 2, scale + 2);
    });
  });

  rows.forEach((row, dy) => {
    [...row].forEach((ch, dx) => {
      if (ch === ".") return;

      ctx.fillStyle = colour(ch);
      ctx.fillRect(x + dx * scale, y + dy * scale, scale, scale);
    });
  });
}

// A sprite on its own canvas, sized in device pixels so each sprite pixel covers a whole number of
// them at any display scaling. box is the [width, height] it is centred in, so a shelf of sprites of
// different sizes lines up.
export function spriteCanvas(rows, artPixels, box = spriteSize(rows)) {
  const dpr = window.devicePixelRatio || 1;
  const px = parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--px")) || 2;
  const k = Math.max(1, Math.round(px * artPixels * dpr));

  const [w, h] = spriteSize(rows);
  const canvas = document.createElement("canvas");
  canvas.width = box[0] * k + 2;
  canvas.height = box[1] * k + 2;
  canvas.style.width = `${canvas.width / dpr}px`;
  canvas.style.height = `${canvas.height / dpr}px`;

  const x = Math.floor((box[0] - w) / 2) * k + 1;
  const y = Math.floor((box[1] - h) / 2) * k + 1;
  sprite(canvas.getContext("2d"), rows, x, y, k);

  return canvas;
}
