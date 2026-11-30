// Gets a page's player the parts a test needs: the money comes from the page's test handle, since
// rewards do not pay for every part, and each tier is bought through the shop in turn.

const TOP_BUILD = ["cpu-1khz", "cpu-10khz", "cpu-100khz", "cpu-1mhz", "ram-8k", "ram-16k", "ram-36k", "monitor-mono", "monitor-colour"];

// Enough for every part in TOP_BUILD, with the current catalog's prices.
const MONEY = 2300;

const installed = (id) => `document.querySelector('[data-part="${id}"] .shop-installed') !== null`;

export async function installPart(browser, id) {
  await browser.evaluate(`document.querySelector('[data-install="${id}"]').click()`);
  await browser.waitFor(installed(id));
}

export async function buyEverything(browser) {
  await browser.evaluate(`window.asmSimulator.giveMoney(${MONEY})`);

  for (const id of TOP_BUILD) {
    if (await browser.evaluate(`document.querySelector('[data-install="${id}"]') !== null`)) {
      await installPart(browser, id);
      continue;
    }

    await browser.evaluate(`document.querySelector('[data-buy="${id}"]').click()`);
    await browser.waitFor(installed(id));
  }

  await browser.waitFor(`document.getElementById("clock").options.length === 6`);
}
