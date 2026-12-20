// Big screen clocks: each .clock ticks in the browser from its round's start (data-start-ms, laptop time) and the
// laptop's time when the ranking was rendered (data-laptop-now-ms). The browser-to-laptop offset is kept unless a new
// fragment shows it moved by more than a second: the fetch delay varies, and following it would make a clock step back.
const ranking = document.getElementById("screen-ranking");
let offsetMs = null;

function readLaptopTime() {
  const rendered = ranking.querySelector("[data-laptop-now-ms]");
  if (!rendered) return;
  const candidateMs = Number(rendered.dataset.laptopNowMs) - Date.now();
  if (offsetMs === null || Math.abs(candidateMs - offsetMs) > 1000) offsetMs = candidateMs;
}

function clockText(elapsedMs) {
  const seconds = Math.max(Math.floor(elapsedMs / 1000), 0);
  const pad = (n) => String(n).padStart(2, "0");
  return `${Math.floor(seconds / 3600)}:${pad(Math.floor(seconds / 60) % 60)}:${pad(seconds % 60)}`;
}

function tick() {
  if (offsetMs === null) return;
  const laptopNowMs = Date.now() + offsetMs;
  for (const clock of ranking.querySelectorAll(".clock")) {
    const elapsedMs = laptopNowMs - Number(clock.dataset.startMs);
    const text = elapsedMs >= Number(clock.dataset.limitMs) ? clock.dataset.limitText : clockText(elapsedMs);
    if (clock.textContent !== text) clock.textContent = text;
  }
}

ranking.addEventListener("refreshed", () => {
  readLaptopTime();
  tick();
});
readLaptopTime();
tick();
setInterval(tick, 250);
