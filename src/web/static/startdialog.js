// The start dialog of the rounds view, opened from a round's card or from the link beside the title. Its elements are
// made at the opening and only updated after: a refresh never takes one away from under a finger or the focus.
import * as Start from "./startrounds.js";

const MAX_LINES = 4;

const dialog = document.getElementById("start-dialog");
const link = document.querySelector("[data-start-several]");
const pageData = document.getElementById("start-data");
const texts = JSON.parse(document.getElementById("start-texts")?.textContent ?? "{}");
const contest = document.querySelector("[data-contest-id]").dataset.contestId;

let data = pageData ? JSON.parse(pageData.textContent) : null;
let state = null;
let sent = false;
let requests = 0;
let latestRequest = 0;

const fill = (key, values = {}) => texts[`rounds.start_${key}`].replace(/\{([a-z_]+)\}/g, (_, name) => values[name]);

const setText = (element, text) => {
  if (element.textContent !== text) element.textContent = text;
};

const part = (selector) => dialog.querySelector(selector);

function titleText(rows) {
  if (rows.length === 0) return state.rows[0]?.locked ? texts["rounds.start_title"] : fill("title_none");
  if (rows.length === 1) return texts["rounds.start_title"];
  if (rows.length === 2) return texts["rounds.start_title_more_one"];
  return texts["rounds.start_title_more"].replace("{count}", rows.length - 1);
}

function bodyText(rows) {
  if (rows.length > 1) return fill("text_many", { rounds: rows.length, teams: rows.reduce((sum, row) => sum + row.teams, 0) });
  if (rows.length === 1) return fill(rows[0].teams === 1 ? "text_one" : "text", rows[0]);
  const [first] = state.rows;
  if (!first?.locked) return fill("text_none");
  return first.stage === "gone" ? fill("text_gone") : fill("text_already", { time: first.start });
}

function metaText(row) {
  if (row.stage === "gone") return fill("meta_gone");
  if (!Start.canStart(row)) return fill("meta_already", { time: row.start });
  return fill(row.teams === 1 ? "meta_one" : "meta", row);
}

function renderShared() {
  const people = Start.shared(state);
  const lines = people.length > MAX_LINES ? people.slice(0, MAX_LINES - 1) : people;
  const wanted = document.createElement("div");
  if (people.length > 0) {
    const list = document.createElement("ul");
    for (const { name, rounds } of lines) {
      const names = rounds.map((round) => (round.stage === "running" ? fill("shared_running", { round: round.name }) : round.name));
      list.append(Object.assign(document.createElement("li"), { textContent: fill("shared_line", { name, rounds: names.join(", ") }) }));
    }
    const title = fill(people.length === 1 ? "shared_one" : "shared", { count: people.length });
    wanted.append(Object.assign(document.createElement("p"), { textContent: title }), list);
    if (people.length > lines.length) {
      wanted.append(Object.assign(document.createElement("p"), { textContent: fill("shared_more", { count: people.length - lines.length }) }));
    }
  }
  const box = part(".start-shared");
  // Written again unchanged, it would be announced again.
  if (box.innerHTML !== wanted.innerHTML) box.replaceChildren(...wanted.childNodes);
}

function render() {
  const rows = Start.starting(state);
  const name = (rows[0] ?? state.rows[0])?.name ?? "";
  const [before, after] = titleText(rows).split("{round}");
  const [start, middle, end] = part("h2").children;
  setText(start, before);
  setText(middle, after === undefined ? "" : name);
  middle.title = middle.textContent;
  setText(end, after ?? "");
  setText(part(".start-text"), bodyText(rows));
  for (const row of state.rows) {
    const element = part(`[data-row="${CSS.escape(row.id)}"]`);
    const box = element.querySelector("input");
    box.checked = row.ticked && Start.canStart(row);
    box.disabled = row.locked || !Start.canStart(row);
    setText(element.querySelector(".pick-name"), row.name);
    element.title = row.name;
    setText(element.querySelector(".pick-meta"), metaText(row));
  }
  const go = part("button.primary");
  go.disabled = rows.length === 0;
  setText(go, rows.length > 1 ? fill("now_many", { count: rows.length }) : fill("now"));
  renderShared();
}

function rowElement(row) {
  const element = part("template").content.firstElementChild.cloneNode(true);
  element.dataset.row = row.id;
  return element;
}

// A list cut between two rows looks whole: it is cut in the middle of one, as some systems hide the scroll bar.
function showThereIsMore(list) {
  if (list.scrollHeight <= list.clientHeight) return;
  const { top, bottom } = list.getBoundingClientRect();
  const middles = [...list.children].map((row) => row.getBoundingClientRect()).map((box) => (box.top + box.bottom) / 2);
  list.style.maxHeight = `${middles.findLast((middle) => middle <= bottom) - top}px`;
}

function open(locked) {
  if (dialog.open) return;
  sent = false;
  state = Start.opened(data, locked);
  const others = state.rows.filter((row) => !row.locked);
  const withList = !locked || others.length > 0;
  dialog.classList.toggle("with-list", withList);
  part("[data-locked]").replaceChildren(...state.rows.filter((row) => row.locked).map(rowElement));
  part("[data-locked]").hidden = !withList;
  part("[data-others]").hidden = !withList;
  part(".picks").replaceChildren(...others.map(rowElement));
  setText(part(".picks-title"), fill(locked ? "also" : "together"));
  for (const element of dialog.querySelectorAll("h2, .start-text")) element.style.removeProperty("min-height");
  part(".picks").style.removeProperty("max-height");
  render();
  dialog.showModal();
  // A round renamed elsewhere, or a shorter text, must not move what is below.
  for (const element of dialog.querySelectorAll("[data-row]")) element.style.height = `${element.offsetHeight}px`;
  for (const element of dialog.querySelectorAll("h2, .start-text")) element.style.minHeight = `${element.offsetHeight}px`;
  showThereIsMore(part(".picks"));
}

async function refresh() {
  const request = ++requests;
  try {
    const response = await fetch(dialog.dataset.url, { cache: "no-store" });
    if (!response.ok) return;
    const fresh = await response.json();
    if (request < latestRequest) return;
    latestRequest = request;
    follow(fresh);
  } catch {
    // The laptop is restarting: the rounds stay as they were until a fetch succeeds.
  }
}

function follow(fresh) {
  if (fresh.contest !== contest) {
    // The notice that another contest is open is behind the dialog.
    dialog.close();
    return;
  }
  data = fresh;
  link.hidden = !Start.severalWaiting(data);
  if (!dialog.open || sent) return;
  state = Start.followed(state, data);
  render();
}

async function openFromCard({ startRound: id, name }) {
  // The card and the dialog are refreshed apart: a round just added or started may be known to one only.
  if (!data.rounds.some((round) => round.id === id && Start.canStart(round))) await refresh();
  open({ id, name });
}

function hiddenField(name, value) {
  return Object.assign(document.createElement("input"), { type: "hidden", name, value });
}

function connect() {
  document.addEventListener("click", (event) => {
    const card = event.target.closest("[data-start-round]");
    if (card) openFromCard(card.dataset);
    else if (event.target.closest("[data-start-several]")) open(null);
  });

  dialog.addEventListener("change", (event) => {
    state = Start.ticked(state, event.target.closest("[data-row]").dataset.row, event.target.checked);
    render();
  });

  // The browser would submit Enter on a checkbox with the first button, which closes the dialog and drops the ticks.
  dialog.addEventListener("keypress", (event) => {
    if (event.key === "Enter" && event.target.matches("input")) event.preventDefault();
  });

  dialog.addEventListener("submit", (event) => {
    if (!event.submitter?.matches(".primary")) return;
    if (sent) {
      event.preventDefault();
      return;
    }
    sent = true;
    part("[data-sent]").replaceChildren(
      hiddenField("contest", contest),
      ...Start.starting(state).flatMap((row) => [hiddenField("round", row.id), hiddenField("name", row.name)]),
    );
  });

  // The browser's Back may show the page as it was left, a start sent from the dialog still open.
  addEventListener("pageshow", (event) => {
    if (event.persisted) dialog.close();
  });

  const delayMs = Number(dialog.dataset.refreshMs);
  const keepFresh = async () => {
    await refresh();
    setTimeout(keepFresh, delayMs);
  };
  setTimeout(keepFresh, delayMs);
}

if (dialog) connect();
