// The rounds view: the cards' clocks, the start dialogs and the to-do list; a card's to-do count filters the list on its
// round. The list's rules are in todolist.js; here it is fetched every data-refresh-ms, shown with the elements the
// server built, and sent the decisions. What is typed, the focus and a form's refusal stay in the elements. Decisions
// are sent with fetch, so a refused one keeps what was typed and shows why beside it.
import { decidingButton } from "./enter.js";
import * as ToDo from "./todolist.js";

const todoBody = document.getElementById("todo-body");
const todoRefreshMs = Number(todoBody?.dataset.refreshMs);
const todoList = todoBody?.querySelector(".todo-list");
let requests = 0;

const readLines = (list) => [...list.children].map((element) => {
  const teams = element.querySelector("[data-lines]");
  return {
    id: element.dataset.line,
    round: element.dataset.round,
    element,
    text: element.querySelector("[data-group-text]")?.textContent,
    lines: teams ? readLines(teams) : [],
  };
});

let toDo = ToDo.initial(todoList ? readLines(todoList) : []);

const clockText = (ms) => {
  const seconds = Math.max(0, Math.floor(ms / 1000));
  const pad = (n) => String(n).padStart(2, "0");
  return `${Math.floor(seconds / 3600)}:${pad(Math.floor(seconds / 60) % 60)}:${pad(seconds % 60)}`;
};

const timeOfDay = (date) => date.toTimeString().slice(0, 8);

function tickClocks() {
  for (const card of document.querySelectorAll("[data-start-ms]")) {
    const elapsedMs = Math.min(Date.now() - Number(card.dataset.startMs), Number(card.dataset.limitMs));
    const clock = card.querySelector("[data-clock]");
    if (clock) clock.textContent = clockText(elapsedMs);
    const stage = card.querySelector("[data-stage-template]");
    const remainingMs = Number(card.dataset.limitMs) - elapsedMs;
    if (stage && remainingMs > 0) stage.textContent = stage.dataset.stageTemplate.replace("%R", clockText(remainingMs));
  }
}

function dispatch(event) {
  toDo = ToDo.reduce(toDo, event);
  render();
  if (event.list) todoBody.dispatchEvent(new CustomEvent("refreshed"));
}

const identifyingAttributes = ["href", "data-filter", "data-toggle", "data-undo", "data-open-form"];
const isSameControl = (a, b) => a.tagName === b.tagName &&
  identifyingAttributes.every((name) => a.getAttribute(name) === b.getAttribute(name));

const mainButton = (line) => line?.element.querySelector("[data-toggle], [data-open-form]");

// The control that takes the focus of one whose element a fetched list replaced.
function successorOf(control) {
  const line = lineOf(control.closest("[data-line]")?.dataset.line);
  const among = line?.element ?? todoBody.querySelector(".todo-filters");
  const same = [...among.querySelectorAll("a, button")].find((other) => isSameControl(other, control) && other.checkVisibility());
  return same ?? (control.matches("[data-filter]") ? among.querySelector('[data-filter="all"]') : mainButton(line));
}

function render() {
  const focused = document.activeElement;
  const filters = todoBody.querySelector(".todo-filters");
  if (toDo.latest.filters && toDo.latest.filters !== filters) filters.replaceWith(toDo.latest.filters);
  for (const button of todoBody.querySelectorAll("[data-filter]")) {
    button.setAttribute("aria-pressed", String(button.dataset.filter === toDo.filter));
  }
  renderLines(todoList, toDo.lines);
  for (const line of toDo.lines) line.element.hidden = !ToDo.isShown(toDo, line);
  todoBody.querySelector(".todo-empty").hidden = toDo.lines.length > 0;
  if (!focused.isConnected) successorOf(focused)?.focus({ preventScroll: true });
}

// An element already in its place is not moved: that would drop its focus.
function renderLines(list, lines) {
  const elements = new Set(lines.map((line) => line.element));
  for (const element of [...list.children]) {
    if (!elements.has(element)) element.remove();
  }
  lines.forEach((line, i) => {
    if (list.children[i] !== line.element) list.insertBefore(line.element, list.children[i] ?? null);
    renderLine(line);
  });
}

function renderLine({ element, open, decided, message, undo, text, lines }) {
  const part = (selector) => element.querySelector(`:scope > ${selector}`);
  element.classList.toggle("open", Boolean(open));
  element.classList.toggle("decided", decided);
  part(".todo-head").querySelector("[data-toggle]")?.setAttribute("aria-expanded", String(Boolean(open)));
  for (const panel of element.querySelectorAll(":scope > .todo-panel")) panel.hidden = open !== (panel.dataset.form ?? true);
  const done = part(".todo-done");
  if (done) {
    done.hidden = message === null;
    const shown = done.querySelector(".todo-done-text");
    // Written again unchanged, it would lose the selection.
    if (shown.textContent !== (message ?? "")) shown.textContent = message;
    done.querySelector("[data-undo]").hidden = !undo;
  }
  const teams = part(".todo-teams");
  if (teams) {
    teams.hidden = !open;
    part(".todo-head").querySelector("[data-group-text]").textContent = text;
    renderLines(teams, lines);
  }
}

async function fetchToDo() {
  const request = ++requests;
  const response = await fetch(todoBody.dataset.todoUrl, { cache: "no-store" });
  if (!response.ok) throw new Error(response.statusText);
  const fresh = document.createElement("template");
  fresh.innerHTML = await response.text();
  return {
    request,
    filters: fresh.content.querySelector(".todo-filters"),
    lines: readLines(fresh.content.querySelector(".todo-list")),
  };
}

// Offline or the laptop is restarting: no list, and the one shown stays as it is until a fetch succeeds.
const listNow = () => fetchToDo().catch(() => null);

async function refreshToDo() {
  const list = await listNow();
  if (list) dispatch({ type: "refreshed", list });
  setTimeout(refreshToDo, todoRefreshMs);
}

const lineOf = (id) => ToDo.find(toDo.lines, id);

function toggleForm(id, form) {
  dispatch({ type: "form_toggled", id, form });
  const { element, open } = lineOf(id);
  if (!open) return;
  const panel = element.querySelector(`:scope > .todo-panel[data-form="${form}"]`);
  for (const input of panel.querySelectorAll("[data-now]")) input.value = timeOfDay(new Date());
  panel.querySelector("input:not([type=hidden])")?.focus();
}

function openAddress() {
  const id = location.hash.slice(1);
  dispatch({ type: "address_opened", id });
  lineOf(id)?.element.scrollIntoView({ block: "center" });
}

async function post(url, body) {
  const response = await fetch(url, {
    method: "POST",
    body,
    headers: { Accept: "application/json" },
  });
  if (response.ok || response.status === 422) return { ok: response.ok, answer: await response.json() };
  throw new Error(response.statusText);
}

// A disabled button may have dropped the focus to the body already.
const holdsFocus = (id) => document.activeElement === document.body || lineOf(id)?.element.contains(document.activeElement);

const isFlag = (id) => lineOf(id)?.element.matches(".todo-flag");

function takeFocus(message) {
  message.tabIndex = -1;
  message.focus();
}

async function showDecided(id, { done, undo }) {
  const list = isFlag(id) ? await listNow() : null;
  const focused = holdsFocus(id);
  dispatch({ type: "decided", id, done, undo, stillFlagged: todoBody.dataset.stillFlagged.replace("%D", () => done), list });
  const line = lineOf(id);
  if (line?.open && focused) takeFocus(line.element.querySelector(":scope > .todo-done"));
}

function showFormError(form, text) {
  const error = form.querySelector(".form-error");
  error.textContent = text;
  error.hidden = false;
}

function showRefused(id, text) {
  const line = lineOf(id);
  if (line?.open) showFormError(line.element.querySelector(":scope > .todo-panel"), text);
  else dispatch({ type: "undo_failed", id, error: text });
}

// The line takes the report as it now is, with what was typed.
async function showStale(id, error) {
  const list = await listNow();
  if (!list) {
    showRefused(id, error);
    return;
  }
  const focused = holdsFocus(id);
  const typed = [...(lineOf(id)?.element.querySelectorAll(":scope > .todo-panel input") ?? [])].filter((input) => input.value !== input.defaultValue);
  dispatch({ type: "stale", id, error, list });
  const line = lineOf(id);
  if (!line?.open) return;
  for (const { name, value } of typed) {
    const input = line.element.querySelector(`:scope > .todo-panel input[name="${name}"]`);
    if (input) input.value = value;
  }
  showRefused(id, error);
  if (focused) takeFocus(line.element.querySelector(".form-error"));
}

async function submit(form, submitter) {
  const flag = form.closest(".todo-flag");
  const buttons = (flag ?? form).querySelectorAll("button");
  if (flag) dispatch({ type: "decision_sent", id: flag.dataset.line });
  for (const button of buttons) button.disabled = true;
  try {
    const { ok, answer } = await post(submitter?.getAttribute("formaction") || form.getAttribute("action"), new URLSearchParams(new FormData(form, submitter)));
    if (answer.stale && flag) {
      await showStale(flag.dataset.line, answer.error);
    } else if (!ok) {
      showFormError(form, answer.error);
    } else if (form.matches("[data-inline]")) {
      location.reload();
    } else {
      form.querySelector(".form-error").hidden = true;
      await showDecided(form.closest("[data-line]").dataset.line, answer);
    }
  } catch {
    showFormError(form, todoBody.dataset.notSaved);
  } finally {
    for (const button of buttons) button.disabled = false;
  }
}

async function undo(id, button) {
  const { url, fields } = lineOf(id).undo;
  button.disabled = true;
  try {
    const { ok, answer } = await post(url, new URLSearchParams(fields));
    if (answer.stale) {
      await showStale(id, answer.error);
    } else if (!ok) {
      showRefused(id, answer.error);
    } else {
      const list = isFlag(id) ? await listNow() : null;
      const focused = holdsFocus(id);
      dispatch({ type: "undone", id, list });
      if (focused) mainButton(lineOf(id))?.focus();
    }
  } catch {
    dispatch({ type: "undo_failed", id, error: todoBody.dataset.notSaved });
  } finally {
    button.disabled = false;
  }
}

document.addEventListener("click", (event) => {
  const target = event.target.closest("[data-open-dialog], [data-open-details], [data-toggle], [data-open-form], [data-filter], [data-show-round], [data-undo]");
  if (!target) return;
  const id = target.closest("[data-line]")?.dataset.line;
  if (target.matches("[data-open-dialog]")) {
    document.getElementById(target.dataset.openDialog).showModal();
  } else if (target.matches("[data-open-details]")) {
    document.getElementById(target.dataset.openDetails).open = true;
  } else if (target.matches("[data-toggle]")) {
    dispatch({ type: "toggled", id });
  } else if (target.matches("[data-open-form]")) {
    toggleForm(id, target.dataset.openForm);
  } else if (target.matches("[data-filter]")) {
    dispatch({ type: "filter_chosen", filter: target.dataset.filter });
  } else if (target.matches("[data-show-round]")) {
    dispatch({ type: "filter_chosen", filter: target.dataset.showRound });
    document.getElementById("todo").scrollIntoView({ block: "nearest" });
  } else if (target.matches("[data-undo]")) {
    undo(id, target);
  }
});

document.addEventListener("submit", (event) => {
  const form = event.target;
  if (!form.matches("[data-decide], [data-inline]")) return;
  event.preventDefault();
  const button = form.matches("[data-decide]") ? decidingButton(form, event.submitter) : event.submitter;
  if (button) submit(form, button);
});

// On the window, so that a menu closed by the same key has said so with preventDefault. A dialog closes after its keydown.
// The focus is not put on the card's link: the cards are not refreshed while they hold it.
addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.defaultPrevented || document.querySelector("dialog[open]")) return;
  const close = document.querySelector(".ranking-panel:target .ranking-head a");
  if (close) location.replace(close.href);
});

tickClocks();
setInterval(tickClocks, 1000);
if (todoBody) {
  render();
  setTimeout(refreshToDo, todoRefreshMs);
  addEventListener("hashchange", openAddress);
  if (location.hash) openAddress();
}
