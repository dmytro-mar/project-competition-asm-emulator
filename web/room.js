// The Computer screen's room: a wall with a carpet, a desk with props, and the monitor. It is drawn
// on one canvas at device resolution, on two whole-pixel grids (the monitor's display and the
// room's props), so everything stays sharp at any display scaling.

const PALETTE = {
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

const colour = (ch) => PALETTE[ch];

const SPRITES = {
  saguaro: [
    "......GG........",
    ".....GggG.......",
    ".....Gg0G.......",
    ".....GggG.......",
    "..GG.G0gG.......",
    ".GggGGggG..GG...",
    ".G0gGGggG.GggG..",
    ".GggGGg0G.Gg0G..",
    "..GGGGggG.GggG..",
    ".....GggGGGggG..",
    ".....G0gGGGGG...",
    ".....GggG.......",
    ".....Gg0G.......",
    ".....GggG.......",
    "...3333333333...",
    "...3222222223...",
    "....32222223....",
    "....32222223....",
    ".....322223.....",
    ".....333333.....",
  ],

  ball: [
    "......rr......",
    ".....r11r.....",
    "......rr......",
    "....GgggggG...",
    "...Gg0gg0ggG..",
    "..Gggggggg0gG.",
    "..G0ggg0gggG..",
    "..GgggggggggG.",
    "...Gg0ggg0gG..",
    "....GGGGGGG...",
    "..3333333333..",
    "..3222222223..",
    "...32222223...",
    "....322223....",
    "....333333....",
  ],

  duck: [
    "....yyy.....",
    "...yyyyy....",
    "...yy4yyaa..",
    "...yyyyyaaa.",
    "....yyyy....",
    ".yyyyyyyyy..",
    "yyyyyyyyyyy.",
    "yyyyy1yyyyy.",
    "yyyy1yyyyyy.",
    ".yyyyyyyyy..",
    "..yyyyyyy...",
  ],

  mug: [
    "...0..0..0...",
    "....0..0..0..",
    "...0..0..0...",
    ".............",
    "2222222222...",
    "2111111112...",
    "2111111112222",
    "2113331112..2",
    "2113131112..2",
    "2113331112222",
    "2111111112...",
    "2111111112...",
    ".22222222....",
  ],

  tea: [
    "...0..0.......",
    "....0..0......",
    "...0..0.......",
    "..00000000....",
    "..0aaaaaa0....",
    "..0aaaaaa0....",
    "..0aaaaaa0....",
    "..1212121211..",
    "..2121212121.1",
    "..1212121212.1",
    "..2121212121.1",
    "..1212121211.1",
    "..2121212121..",
    "...11111111...",
    "..1111111111..",
  ],

  floppy: [
    "3333333333333.",
    "33222222223333",
    "33222244223333",
    "33222244223333",
    "33222222223333",
    "33333333333333",
    "33000000000033",
    "33044444440033",
    "33000000000033",
    "33044440000033",
    "33000000000033",
    "33333333333333",
  ],

  lamp: [
    "......3333......",
    ".....311113.....",
    "....31111113....",
    "...3111111113...",
    "...0000000000...",
    "......33........",
    ".......33.......",
    "........33......",
    ".........33.....",
    "..........33....",
    ".........33.....",
    "........33......",
    ".......33.......",
    "......33........",
    "....33333333....",
    "...3222222223...",
  ],
};

const STACK = [
  { title: "HOW TO EXIT VIM", body: "3", ink: "1", shift: 4 },
  { title: "OFF-BY-ONE ERRORS", body: "2", ink: "0", shift: 0 },
  { title: "HELLO WORLD 2ND ED", body: "1", ink: "4", shift: 8 },
];

const FONT = 11;
const GLYPH = 7;

const spriteSize = (rows) => [Math.max(...rows.map((r) => r.length)), rows.length];

// Props are drawn at two room pixels per prop pixel and get a one-pixel dark outline, so they
// stay visible on a desk of the same colour.
function sprite(ctx, rows, x, y, scale) {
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

// Canvas text is anti-aliased; snapping each pixel to on or off keeps the glyphs on the pixel grid.
function text(ctx, str, x, y, ink) {
  const off = document.createElement("canvas");
  off.width = str.length * GLYPH + 2;
  off.height = FONT + 2;

  const o = off.getContext("2d");
  o.font = `${FONT}px "Departure Mono"`;
  o.textBaseline = "top";
  o.fillStyle = "#fff";
  o.fillText(str, 1, 1);

  const data = o.getImageData(0, 0, off.width, off.height).data;
  ctx.fillStyle = colour(ink);

  for (let py = 0; py < off.height; py++) {
    for (let px = 0; px < off.width; px++) {
      if (data[(py * off.width + px) * 4 + 3] >= 128) ctx.fillRect(x + px, y + py, 1, 1);
    }
  }
}

function stack(ctx, x, baseline) {
  let y = baseline;

  for (const b of STACK) {
    const w = b.title.length * GLYPH + 10;
    const left = x + b.shift;
    y -= 14;

    ctx.fillStyle = colour("4");
    ctx.fillRect(left, y, w, 14);
    ctx.fillStyle = colour(b.body);
    ctx.fillRect(left + 1, y + 1, w - 2, 12);
    ctx.fillStyle = colour("0");
    ctx.fillRect(left + w - 4, y + 2, 2, 10);
    text(ctx, b.title, left + 3, y + 1, b.ink);
  }
}

function diamond(ctx, mx, my, r, c) {
  ctx.fillStyle = colour(c);

  for (let dy = -r; dy <= r; dy++) {
    const span = r - Math.abs(dy);
    ctx.fillRect(Math.round(mx - span), Math.round(my + dy), span * 2 + 1, 1);
  }
}

function carpet(ctx, x, y, w, h) {
  ctx.fillStyle = colour("1");
  for (let i = 0; i < w; i += 2) {
    ctx.fillRect(x + i, y - 3, 1, 3);
    ctx.fillRect(x + i, y + h, 1, 3);
  }

  ctx.fillStyle = colour("3");
  ctx.fillRect(x, y, w, h);
  ctx.fillStyle = colour("r");
  ctx.fillRect(x + 3, y + 3, w - 6, h - 6);

  ctx.fillStyle = colour("1");
  for (let i = 0; i < w - 6; i++) {
    const zig = Math.abs((i % 8) - 4);
    ctx.fillRect(x + 3 + i, y + 4 + zig, 1, 1);
    ctx.fillRect(x + 3 + i, y + h - 5 - zig, 1, 1);
  }

  for (let i = 0; i < h - 6; i++) {
    const zig = Math.abs((i % 8) - 4);
    ctx.fillRect(x + 4 + zig, y + 3 + i, 1, 1);
    ctx.fillRect(x + w - 5 - zig, y + 3 + i, 1, 1);
  }

  const cx = x + w / 2;
  const cy = y + h / 2;

  diamond(ctx, cx, cy, 12, "1");
  diamond(ctx, cx, cy, 9, "r");
  diamond(ctx, cx, cy, 6, "0");
  diamond(ctx, cx, cy, 3, "4");

  // The side medallions sit where the LC-3 monitor leaves them in view and a 16:9 one hides them
  // whole, so they never peek out from behind a monitor edge.
  for (const side of [-1, 1]) {
    diamond(ctx, cx + side * (w / 2 - 30), cy, 7, "1");
    diamond(ctx, cx + side * (w / 2 - 30), cy, 4, "G");
    diamond(ctx, cx + side * (w / 2 - 30), cy, 1, "0");
  }
}

// The monitor is drawn at its own scale: one emulated pixel is s device pixels, so every pixel of
// the display shows and none is blurred. Props use the room pixel (k device pixels) instead.
export const MONITORS = {
  lc3: { screen: [128, 124] },
  wide: { screen: [224, 126] },
};

const BEZEL = 8;
const CHIN = 24;
const STAND = 12;
const P = 2;
const MARGIN = 6;
const GAP = 8;
const DESK = 20;
const CARPET_RISE = 30;

// The carpet reaches this many room pixels past each side of the monitor.
const CARPET_OVERHANG = 16;

// Prop sizes in room pixels.
function size(name) {
  if (SPRITES[name]) {
    const [w, h] = spriteSize(SPRITES[name]);
    return [w * P, h * P];
  }

  if (name === "floppies") return [size("floppy")[0] + 2, size("floppy")[1] + 3];
  if (name === "stack") return [Math.max(...STACK.map((b) => b.shift + b.title.length * GLYPH + 10)), STACK.length * 14];
}

const rowWidth = (names) => names.reduce((sum, n) => sum + size(n)[0], 0) + GAP * (names.length - 1);
const rowHeight = (names) => Math.max(...names.map((n) => size(n)[1]));

// The monitor block in device pixels: bezel, chin with the logo, and stand.
function monitorSize(model, k, s) {
  const [sw, sh] = MONITORS[model].screen;
  return { w: sw * s + 2 * BEZEL * k, h: sh * s + (BEZEL + CHIN + STAND) * k };
}

// Lays props out left to right in device pixels, centred in [left, right], standing on the baseline.
function row(names, left, right, baseline, k) {
  let x = left + Math.floor((right - left - rowWidth(names) * k) / 2);

  return names.map((name) => {
    const [w, h] = size(name);
    const rect = { name, x, y: baseline - h * k, w: w * k, h: h * k };
    x += (w + GAP) * k;

    return rect;
  });
}

function wallAround(mx, my, mon, k) {
  const cw = Math.ceil(mon.w / k) + 2 * CARPET_OVERHANG;
  const ch = Math.ceil((mon.h * 0.6) / k);

  return [
    { name: "carpet", x: mx + Math.floor((mon.w - cw * k) / 2), y: my - CARPET_RISE * k, w: cw * k, h: (ch + 6) * k },
    { name: "monitor", x: mx, y: my, w: mon.w, h: mon.h },
  ];
}

function duckOn(mx, my, mon, k) {
  const [dw, dh] = size("duck");
  return { name: "duck", x: mx + mon.w - (dw + 6) * k, y: my - dh * k, w: dw * k, h: dh * k };
}

// Wide: props stand on the desk to both sides of the monitor.
const WIDE = (() => {
  const left = ["stack", "saguaro"];
  const right = ["ball", "tea", "mug", "floppies", "lamp"];
  const side = Math.max(rowWidth(left), rowWidth(right), CARPET_OVERHANG);

  return {
    need: (k, mon) => [
      2 * (MARGIN + GAP + side) * k + mon.w,
      Math.max((MARGIN + CARPET_RISE + DESK) * k + mon.h, (MARGIN + rowHeight([...left, ...right]) + DESK) * k),
    ],

    place(W, H, k, mon) {
      const deskY = H - DESK * k;
      const mx = Math.floor((W - mon.w) / 2);
      const my = deskY - mon.h;

      return {
        deskY,
        rects: [
          ...wallAround(mx, my, mon, k),
          ...row(left, MARGIN * k, mx - GAP * k, deskY, k),
          ...row(right, mx + mon.w + GAP * k, W - MARGIN * k, deskY, k),
          duckOn(mx, my, mon, k),
        ],
      };
    },
  };
})();

// Side: a few props stand beside the monitor and the rest line the front of a deeper desk below it.
const SIDE = (() => {
  const left = ["saguaro"];
  const right = ["ball", "tea", "lamp"];
  const front = ["stack", "mug", "floppies"];
  const side = Math.max(rowWidth(left), rowWidth(right), CARPET_OVERHANG);
  const depth = rowHeight(front) + GAP + MARGIN;

  return {
    need: (k, mon) => [
      Math.max(2 * (MARGIN + GAP + side) * k + mon.w, (2 * MARGIN + rowWidth(front)) * k),
      (MARGIN + CARPET_RISE + depth) * k + mon.h,
    ],

    place(W, H, k, mon) {
      const deskY = H - depth * k;
      const mx = Math.floor((W - mon.w) / 2);
      const my = deskY - mon.h;

      return {
        deskY,
        rects: [
          ...wallAround(mx, my, mon, k),
          ...row(left, MARGIN * k, mx - GAP * k, deskY, k),
          ...row(right, mx + mon.w + GAP * k, W - MARGIN * k, deskY, k),
          ...row(front, MARGIN * k, W - MARGIN * k, H - MARGIN * k, k),
          duckOn(mx, my, mon, k),
        ],
      };
    },
  };
})();

// Tall: the monitor stands at the back of the desk and the props fill two rows in front of it.
const TALL = (() => {
  const back = ["saguaro", "ball", "tea", "mug", "lamp"];
  const front = ["stack", "floppies"];

  return {
    need: (k, mon) => [
      Math.max(mon.w + 2 * (MARGIN + CARPET_OVERHANG) * k, (2 * MARGIN + Math.max(rowWidth(back), rowWidth(front))) * k),
      (2 * MARGIN + CARPET_RISE + 3 * GAP + rowHeight(back) + rowHeight(front)) * k + mon.h,
    ],

    place(W, H, k, mon) {
      const frontBase = H - MARGIN * k;
      const backBase = frontBase - (rowHeight(front) + GAP) * k;
      const deskY = backBase - (rowHeight(back) + GAP) * k;
      const mx = Math.floor((W - mon.w) / 2);
      const my = deskY - mon.h;

      return {
        deskY,
        rects: [
          ...wallAround(mx, my, mon, k),
          ...row(back, MARGIN * k, W - MARGIN * k, backBase, k),
          ...row(front, MARGIN * k, W - MARGIN * k, frontBase, k),
          duckOn(mx, my, mon, k),
        ],
      };
    },
  };
})();

const LAYOUTS = { wide: WIDE, side: SIDE, tall: TALL };

// Props stay in proportion to the monitor: one display pixel is 2 to 3 room pixels, so neither
// dwarfs the other at any size. Within that, the display gets the largest scale s at which some
// arrangement fits with the monitor taking more than half the room and room pixels of at least
// about two thirds of a CSS pixel; then the props get the largest room pixel that fits. Ties
// between arrangements go to the earlier one.
const RATIO_LOW = 2;
const RATIO_HIGH = [3, 4];

export function plan(deviceW, deviceH, model = "lc3", dpr = 1) {
  const [sw, sh] = MONITORS[model].screen;
  const kMin = Math.max(1, Math.ceil(dpr * 0.6));
  const sMax = Math.max(1, Math.floor(Math.min(deviceW / sw, deviceH / sh)));

  const fits = (name, k, s, dominant) => {
    const mon = monitorSize(model, k, s);
    const [w, h] = LAYOUTS[name].need(k, mon);
    if (w > deviceW || h > deviceH) return false;

    return !dominant || mon.w > deviceW / 2 || mon.h > deviceH / 2;
  };

  const search = (lowK, highK, dominant = false) => {
    for (let s = sMax; s >= 1; s--) {
      for (let k = highK(s); k >= lowK(s); k--) {
        const name = Object.keys(LAYOUTS).find((n) => fits(n, k, s, dominant));
        if (name) return { name, k, s };
      }
    }

    return null;
  };

  const inProportion = (high) =>
    search((s) => Math.max(kMin, Math.ceil(s / high)), (s) => Math.floor(s / RATIO_LOW), true);

  // A wide, short room at one device pixel per CSS pixel can only keep the monitor dominant with
  // slightly smaller props. In windows too small for any proportion, the props keep their smallest
  // readable size and the display shrinks towards them instead of leaving them as specks.
  const best =
    inProportion(RATIO_HIGH[0]) ??
    inProportion(RATIO_HIGH[1]) ??
    search(() => kMin, (s) => Math.max(kMin, Math.floor(s / RATIO_LOW))) ??
    search(() => 1, (s) => s) ?? { name: "tall", k: 1, s: 1 };

  const mon = monitorSize(model, best.k, best.s);
  const placed = LAYOUTS[best.name].place(deviceW, deviceH, best.k, mon);
  const box = placed.rects.find((r) => r.name === "monitor");

  return {
    layout: best.name,
    k: best.k,
    s: best.s,
    W: deviceW,
    H: deviceH,
    ...placed,
    screen: { x: box.x + BEZEL * best.k, y: box.y + BEZEL * best.k, w: sw * best.s, h: sh * best.s },
  };
}

function drawMonitor(ctx, model, r, k, s) {
  const [sw, sh] = MONITORS[model].screen;
  const w = r.w;
  const h = r.h - STAND * k;
  const middle = r.x + Math.round(w / 2);

  ctx.fillStyle = colour("1");
  ctx.fillRect(r.x, r.y, w, h);
  ctx.fillStyle = colour("2");
  ctx.fillRect(r.x + w - 2 * k, r.y + 2 * k, 2 * k, h - 2 * k);
  ctx.fillRect(r.x + 2 * k, r.y + h - 2 * k, w - 2 * k, 2 * k);
  ctx.fillStyle = colour("3");
  ctx.fillRect(r.x + (BEZEL - 1) * k, r.y + (BEZEL - 1) * k, sw * s + 2 * k, sh * s + 2 * k);
  ctx.fillStyle = colour("4");
  ctx.fillRect(r.x + BEZEL * k, r.y + BEZEL * k, sw * s, sh * s);

  ctx.setTransform(k, 0, 0, k, middle - GLYPH * k, r.y + BEZEL * k + sh * s + 6 * k);
  text(ctx, "LC", 0, 0, "3");
  ctx.setTransform(1, 0, 0, 1, 0, 0);

  ctx.fillStyle = colour("2");
  ctx.fillRect(middle - 10 * k, r.y + h, 20 * k, 8 * k);
  ctx.fillStyle = colour("1");
  ctx.fillRect(middle - 26 * k, r.y + h + 8 * k, 52 * k, 4 * k);
}

// Video memory holds 15-bit RGB. Black (x0000) is the screen's own dark colour instead, so an
// untouched display matches the room's palette; every other colour is shown as it is.
const OFF = [0x43, 0x36, 0x33];

function videoColour(word) {
  if ((word & 0x7fff) === 0) return OFF;

  const five = (shift) => {
    const v = (word >> shift) & 31;
    return (v << 3) | (v >> 2);
  };

  return [five(10), five(5), five(0)];
}

function paintVideo(canvas, words, width, height) {
  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width;
    canvas.height = height;
  }

  const image = new ImageData(width, height);

  for (let i = 0; i < width * height; i++) {
    const [r, g, b] = videoColour(words[i] ?? 0);
    image.data.set([r, g, b, 255], i * 4);
  }

  canvas.getContext("2d").putImageData(image, 0, 0);
}

// Props are drawn in room pixels: the transform scales them by k and moves them into place.
function drawProp(ctx, r, k) {
  ctx.setTransform(k, 0, 0, k, r.x, r.y);

  if (r.name === "carpet") carpet(ctx, 0, 3, r.w / k, r.h / k - 6);
  else if (r.name === "stack") stack(ctx, 0, r.h / k);
  else if (r.name === "floppies") {
    sprite(ctx, SPRITES.floppy, 0, 3, P);
    sprite(ctx, SPRITES.floppy, 2, 0, P);
  } else sprite(ctx, SPRITES[r.name], 0, 0, P);

  ctx.setTransform(1, 0, 0, 1, 0, 0);
}

function draw(ctx, p, model) {
  const { k } = p;

  ctx.fillStyle = colour("4");
  ctx.fillRect(0, 0, p.W, p.H);

  // Faint wallpaper stripes keep the wall from reading as an empty void.
  ctx.fillStyle = colour("3");
  for (let x = 6 * k; x < p.W; x += 24 * k) ctx.fillRect(x, 0, k, p.deskY);

  drawProp(ctx, p.rects.find((r) => r.name === "carpet"), k);

  ctx.fillStyle = colour("2");
  ctx.fillRect(0, p.deskY, p.W, 3 * k);
  ctx.fillStyle = colour("3");
  ctx.fillRect(0, p.deskY + 3 * k, p.W, p.H - p.deskY - 3 * k);

  for (const r of p.rects) {
    if (r.name === "monitor") drawMonitor(ctx, model, r, k, p.s);
    else if (r.name !== "carpet") drawProp(ctx, r, k);
  }
}

// The room fills `box` down to the bottom of the window, leaving room for whatever follows it
// (`below`, e.g. the keyboard field); `screen` is placed over the monitor's display. `watch` lists
// elements whose size changes the space left, such as the keyboard field once the font loads.
export function createRoom(box, screen, { below = () => 0, watch = [], model = "lc3" } = {}) {
  const canvas = document.createElement("canvas");
  canvas.className = "room-canvas";
  box.prepend(canvas);

  // The emulated display sits under the console text: one canvas pixel per video pixel, scaled by
  // CSS to the display, where each one is a whole number of device pixels and so stays sharp.
  const video = document.createElement("canvas");
  video.className = "room-video";
  screen.before(video);

  let current = null;

  function render() {
    if (!box.clientWidth) return;

    const dpr = window.devicePixelRatio || 1;
    const top = box.getBoundingClientRect().top + window.scrollY;
    const cssH = Math.max(120, window.innerHeight - top - below());
    const p = plan(Math.floor(box.clientWidth * dpr), Math.floor(cssH * dpr), model, dpr);

    canvas.width = p.W;
    canvas.height = p.H;
    canvas.style.width = `${p.W / dpr}px`;
    canvas.style.height = `${p.H / dpr}px`;
    draw(canvas.getContext("2d"), p, model);

    box.style.setProperty("--screen-px", `${p.s / dpr}px`);

    for (const layer of [video, screen]) {
      layer.style.left = `${canvas.offsetLeft + p.screen.x / dpr}px`;
      layer.style.top = `${canvas.offsetTop + p.screen.y / dpr}px`;
      layer.style.width = `${p.screen.w / dpr}px`;
      layer.style.height = `${p.screen.h / dpr}px`;
    }

    current = { ...p, dpr };
  }

  // Redrawing resizes the box, so it waits for the next frame and only reacts to a new width or a
  // watched element's new size; otherwise each redraw would trigger the next.
  let seen = "";
  let frame = 0;

  const observer = new ResizeObserver(() => {
    const now = [box.clientWidth, ...watch.map((e) => e.offsetHeight)].join();
    if (now === seen) return;

    seen = now;
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(render);
  });

  for (const element of [box, ...watch]) observer.observe(element);

  window.addEventListener("resize", render);
  document.fonts.load(`${FONT}px "Departure Mono"`).finally(render);

  return {
    render,

    // words is the framebuffer, row by row, as 15-bit RGB.
    drawScreen(words, width, height) {
      paintVideo(video, words, width, height);
    },

    get layout() {
      return current;
    },

    setModel(name) {
      model = name;
      render();
    },
  };
}
