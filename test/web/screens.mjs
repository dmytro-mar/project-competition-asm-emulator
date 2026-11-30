// Browser viewports (CSS px, after the browser's own bars) and device pixel ratios of common devices.
const devices = [
  ["phone portrait", 390, 664, 3],
  ["small phone portrait", 360, 640, 3],
  ["phone landscape", 844, 340, 3],
  ["small phone landscape", 740, 300, 3],
  ["tablet portrait", 820, 1100, 2],
  ["small tablet portrait", 768, 950, 2],
  ["tablet landscape", 1180, 740, 2],
  ["small tablet landscape", 1024, 690, 2],
  ["laptop 1366", 1366, 657, 1],
  ["laptop 1266 at 125%", 1266, 940, 1.25],
  ["macbook", 1440, 790, 2],
  ["desktop 1080p", 1920, 960, 1],
  ["desktop 1440p", 2560, 1300, 1],
  ["desktop 4k at 200%", 1920, 960, 2],
];

// Split screen: phones held upright split top and bottom, everything else side by side.
export const screens = devices.flatMap(([name, width, height, scale]) => {
  const split = name.includes("phone portrait")
    ? { name: `${name} split`, width, height: Math.floor(height / 2), scale }
    : { name: `${name} split`, width: Math.floor(width / 2), height, scale };

  return [{ name, width, height, scale }, split];
});

export const fileName = (screen) => screen.name.replace(/[^a-z0-9]+/gi, "-");
