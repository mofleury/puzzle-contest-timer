// Big screen: each ranking shows the leaders that fit in its card and counts the others; each .clock counts down in the browser to its round's time limit (data-limit-end-ms, laptop time) from the
// laptop's time when the content was rendered (data-laptop-now-ms). The browser-to-laptop offset is kept unless a new
// fragment shows it moved by more than a second: the fetch delay varies, and following it would make a clock step back.
const ranking = document.getElementById("screen-ranking");
const strip = document.getElementById("screen-strip");
const FOCUS_KEY = "screen-choice-focused";
let offsetMs = null;

function readLaptopTime() {
  const rendered = ranking.querySelector("[data-laptop-now-ms]");
  if (!rendered) return;
  const candidateMs = Number(rendered.dataset.laptopNowMs) - Date.now();
  if (offsetMs === null || Math.abs(candidateMs - offsetMs) > 1000) offsetMs = candidateMs;
}

function clockText(seconds) {
  const pad = (n) => String(n).padStart(2, "0");
  return `${Math.floor(seconds / 3600)}:${pad(Math.floor(seconds / 60) % 60)}:${pad(seconds % 60)}`;
}

function tick() {
  if (offsetMs === null) return;
  const laptopNowMs = Date.now() + offsetMs;
  for (const clock of ranking.querySelectorAll(".clock")) {
    const leftMs = Math.min(Number(clock.dataset.limitEndMs) - laptopNowMs, Number(clock.dataset.limitMs));
    const reached = leftMs <= 0;
    const text = reached ? clock.dataset.limitText : clockText(Math.ceil(leftMs / 1000));
    clock.classList.toggle("screen-card-text", reached);
    if (clock.textContent !== text) clock.textContent = text;
  }
}

// The least a column needs for a rank, a number, most of a name and a result.
const COLUMN_WIDTH_EM = 17;

function showLeaders(list) {
  const teams = [...list.querySelectorAll("li:not(.screen-more)")];
  const more = list.querySelector(".screen-more");
  const style = getComputedStyle(list);
  const columnWidth = COLUMN_WIDTH_EM * parseFloat(style.fontSize);
  const rowsThatFit = Math.max(1, Math.floor(list.clientHeight / parseFloat(style.gridAutoRows)));
  const columnsThatFit = Math.max(1, Math.floor(list.clientWidth / columnWidth));
  const columns = teams.length > rowsThatFit ? columnsThatFit : 1;
  const places = rowsThatFit * columns;
  const shown = teams.length > places ? places - 1 : teams.length;
  const left = teams.length - shown;
  list.style.gridTemplateRows = `repeat(${rowsThatFit}, ${style.gridAutoRows})`;
  list.style.gridTemplateColumns = `repeat(${columns}, minmax(0, 1fr))`;
  teams.forEach((team, i) => (team.hidden = i >= shown));
  more.hidden = left === 0;
  more.textContent = left === 1 ? more.dataset.textOne : more.dataset.text.replace("%N", left);
}

function showAllLeaders() {
  ranking.querySelectorAll(".screen-ranking").forEach(showLeaders);
}

function focusChoice(choice) {
  strip.querySelector(`[data-choice="${CSS.escape(choice)}"]`)?.focus({ preventScroll: true });
}

// The strip stays out of the refreshed element and changes only when its choices do: replacing it would lose the focus,
// and a tap under way.
function updateStrip() {
  const fresh = ranking.querySelector(".screen-choices");
  const shown = strip.querySelector(".screen-choices");
  fresh?.remove();
  if (fresh && shown?.isEqualNode(fresh)) return;
  const focused = strip.querySelector(":focus")?.dataset.choice;
  strip.replaceChildren(...(fresh ? [fresh] : []));
  if (focused) focusChoice(focused);
}

// A choice opens a new page: the focus follows whoever chose with the keyboard, for whom detail is 0.
strip.addEventListener("click", (event) => {
  const choice = event.target.closest("[data-choice]");
  if (choice && event.detail === 0) sessionStorage.setItem(FOCUS_KEY, choice.dataset.choice);
});
const chosen = sessionStorage.getItem(FOCUS_KEY);
sessionStorage.removeItem(FOCUS_KEY);
if (chosen) focusChoice(chosen);

ranking.addEventListener("refreshed", () => {
  updateStrip();
  readLaptopTime();
  tick();
  showAllLeaders();
});
readLaptopTime();
tick();
showAllLeaders();
new ResizeObserver(showAllLeaders).observe(ranking);
setInterval(tick, 250);
