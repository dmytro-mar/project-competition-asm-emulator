// The Challenges tab and the results of a Check. Whether a challenge is solved lives in the game
// state (shop.js); this only draws it.

// Shows typed keys and printed text on one line, with each newline as a visible Enter mark.
const keys = (text) => text.replaceAll("\n", "⏎");

// onStart(challenge) is called when a challenge's Start button is pressed.
export function renderChallenges(container, challenges, game, onStart) {
  container.replaceChildren(
    ...challenges.map((challenge) => {
      const card = document.createElement("article");
      card.className = "challenge-card";
      card.dataset.challenge = challenge.id;
      card.classList.toggle("solved", game.solved.has(challenge.id));

      const title = document.createElement("h3");
      title.textContent = challenge.title;

      const task = document.createElement("p");
      task.className = "challenge-task";
      task.textContent = challenge.task;

      const reward = document.createElement("span");
      reward.className = "muted";
      reward.textContent = game.solved.has(challenge.id) ? `Solved · $${challenge.reward} paid` : `Reward $${challenge.reward}`;

      const start = document.createElement("button");
      start.type = "button";
      start.textContent = "Start";
      start.addEventListener("click", () => onStart(challenge));

      const footer = document.createElement("div");
      footer.className = "row challenge-footer";
      footer.append(reward, start);

      card.append(title, task, footer);

      return card;
    }),
  );
}

export function renderResults(container, report, paid) {
  const passed = report.cases.filter((c) => c.passed).length;

  const summary = document.createElement("p");
  summary.className = "check-summary";
  summary.textContent = report.passed
    ? `Passed all ${report.cases.length} case${report.cases.length === 1 ? "" : "s"}! ${paid ? `+$${paid}` : "Already paid."}`
    : `${passed} of ${report.cases.length} cases passed`;

  const items = report.cases.map((c, i) => {
    const item = document.createElement("li");
    item.className = c.passed ? "passed" : "failed";

    const lines = [`${c.passed ? "✓" : "✗"} case ${i + 1}${c.input ? `, typed "${keys(c.input)}"` : ""}`];

    if (!c.passed) {
      lines.push(`  expected "${keys(c.expected)}"`);
      lines.push(c.error ? `  ${c.error}` : `  got "${keys(c.got)}"`);
    }

    item.textContent = lines.join("\n");

    return item;
  });

  const list = document.createElement("ul");
  list.append(...items);

  container.replaceChildren(summary, list);
}
