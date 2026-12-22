// Big screen: each .clock counts down in the browser to its round's time limit (data-limit-end-ms, laptop time) from the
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
    clock.classList.toggle("screen-countdown-text", reached);
    if (clock.textContent !== text) clock.textContent = text;
  }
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
});
readLaptopTime();
tick();
setInterval(tick, 250);
