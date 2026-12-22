// The rounds view: the cards' clocks, the start dialogs and the to-do list; a card's to-do count filters the list on its
// round. The list is fetched again every data-refresh-ms and merged in place: a line the organizer has open, or has
// decided, stays where it is with what is typed in it, until the page is reloaded. Decisions are sent with fetch, so a
// refused one keeps what was typed and shows why beside it. A flag's line is greyed as decided only once the list
// fetched after the decision no longer holds it; else it takes that list's content and stays to decide.

const todoBody = document.getElementById("todo-body");
const todoRefreshMs = Number(todoBody?.dataset.refreshMs);
let filter = "all";

// By line, until the page is reloaded: the filter each flag was last decided under, and the decisions that left their
// flag open.
const decidedUnder = new Map();
const stillFlagged = new Map();

let requests = 0;
let newest = { request: 0, content: null };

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

const isKept = (line) =>
  line.classList.contains("open") || line.classList.contains("decided") || line.querySelector(".open, .decided") !== null;

function newLine(freshLine) {
  const line = document.importNode(freshLine, true);
  const answer = stillFlagged.get(line.dataset.line);
  if (answer) showDone(line, todoBody.dataset.stillFlagged.replace("%D", () => answer.done), answer.undo);
  return line;
}

// merge puts the fresh lines into the list, keeping the kept lines (and their nodes, so focus and typing survive) in
// their place; a kept line that is no longer to do, or a flag that a decision may have moved to another round, stays
// after the line it followed.
function merge(list, freshList) {
  const fresh = new Map([...freshList.children].map((line) => [line.dataset.line, line]));
  const old = [...list.children];
  const kept = new Map(old.filter(isKept).map((line) => [line.dataset.line, line]));
  const heldInPlace = new Set(old.map((line) => line.dataset.line).filter((id) => decidedUnder.has(id)));
  const order = [...fresh.keys()].filter((id) => !heldInPlace.has(id));
  let anchor = null;
  for (const line of old) {
    const id = line.dataset.line;
    if (!fresh.has(id) && !kept.has(id)) continue;
    if (!order.includes(id)) order.splice(anchor === null ? 0 : order.indexOf(anchor) + 1, 0, id);
    anchor = id;
  }
  for (const line of old) {
    if (!kept.has(line.dataset.line)) line.remove();
  }
  for (const [id, line] of kept) {
    if (!line.matches("[data-group]")) continue;
    const freshLine = fresh.get(id);
    if (freshLine) line.querySelector("[data-group-text]").textContent = freshLine.querySelector("[data-group-text]").textContent;
    merge(line.querySelector("[data-lines]"), freshLine?.querySelector("[data-lines]") ?? document.createElement("ul"));
  }
  let next = list.firstElementChild;
  for (const id of order) {
    const line = kept.get(id) ?? newLine(fresh.get(id));
    if (line === next) {
      next = next.nextElementSibling;
    } else {
      list.insertBefore(line, next);
    }
  }
}

function applyFilter() {
  for (const button of todoBody.querySelectorAll("[data-filter]")) {
    button.setAttribute("aria-pressed", String(button.dataset.filter === filter));
  }
  const list = todoBody.querySelector(".todo-list");
  for (const line of list.children) {
    line.hidden = filter !== "all" && line.dataset.round !== filter && decidedUnder.get(line.dataset.line) !== filter;
  }
  todoBody.querySelector(".todo-empty").hidden = list.children.length > 0;
}

// Answers can arrive out of order: the content given is that of the latest request answered so far, so a list asked for
// before a decision never replaces one asked for after it.
async function fetchToDo() {
  const request = ++requests;
  const response = await fetch(todoBody.dataset.todoUrl, { cache: "no-store" });
  if (!response.ok) throw new Error(response.statusText);
  const fresh = document.createElement("template");
  fresh.innerHTML = await response.text();
  if (request > newest.request) newest = { request, content: fresh.content };
  return newest.content;
}

function applyToDo(content) {
  todoBody.querySelector(".todo-filters").replaceWith(document.importNode(content.querySelector(".todo-filters"), true));
  merge(todoBody.querySelector(".todo-list"), content.querySelector(".todo-list"));
  applyFilter();
  todoBody.dispatchEvent(new CustomEvent("refreshed"));
}

async function refreshToDo() {
  try {
    applyToDo(await fetchToDo());
  } catch {
    // Offline or the laptop is restarting: the list stays as it is until a fetch succeeds.
  }
  setTimeout(refreshToDo, todoRefreshMs);
}

function setOpen(line, open) {
  line.classList.toggle("open", open);
  const toggle = line.querySelector(":scope > .todo-head [data-toggle]");
  if (toggle) toggle.setAttribute("aria-expanded", String(open));
  const panel = line.querySelector(":scope > .todo-panel, :scope > .todo-teams");
  if (panel) panel.hidden = !open;
}

function openForm(row, kind) {
  let open = false;
  for (const form of row.querySelectorAll(":scope > .todo-panel")) {
    form.hidden = form.dataset.form !== kind || !form.hidden;
    if (!form.hidden) {
      open = true;
      for (const input of form.querySelectorAll("[data-now]")) input.value = timeOfDay(new Date());
      form.querySelector("input:not([type=hidden])")?.focus();
    }
  }
  row.classList.toggle("open", open);
}

function showLine(id) {
  const line = document.getElementById(id);
  if (!line || !line.matches("[data-line]")) return;
  filter = "all";
  applyFilter();
  if (!isKept(line)) setOpen(line, true);
  line.scrollIntoView({ block: "center" });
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

function showDone(line, text, undo) {
  const done = line.querySelector(":scope > .todo-done");
  done.querySelector(".todo-done-text").textContent = text;
  done.querySelector("[data-undo]").hidden = !undo;
  done.hidden = false;
  line.undo = undo;
}

function showDecided(line, answer) {
  line.classList.remove("open");
  line.classList.add("decided");
  for (const panel of line.querySelectorAll(":scope > .todo-panel, :scope > .todo-teams")) panel.hidden = true;
  showDone(line, answer.done, answer.undo);
}

// A disabled button may have dropped the focus to the body already.
const holdsFocus = (line) => document.activeElement === document.body || line.contains(document.activeElement);

function takeFocus(message) {
  message.tabIndex = -1;
  message.focus();
}

// The line leaves the kept ones for the merge to replace it with its content in the list just fetched.
function reopenFresh(line, content) {
  setOpen(line, false);
  line.classList.remove("decided");
  applyToDo(content);
  const fresh = document.getElementById(line.dataset.line);
  setOpen(fresh, true);
  return fresh;
}

async function showFlagDecided(line, answer) {
  const id = line.dataset.line;
  const content = await fetchToDo().catch(() => null);
  if (!content?.getElementById(id)) {
    stillFlagged.delete(id);
    showDecided(line, answer);
    if (content) applyToDo(content);
    return;
  }
  const focused = holdsFocus(line);
  stillFlagged.set(id, answer);
  const flagged = reopenFresh(line, content);
  if (focused) takeFocus(flagged.querySelector(":scope > .todo-done"));
}

function showError(line, text) {
  const error = line.querySelector(":scope > .todo-panel:not([hidden]) > .form-error") ?? line.querySelector(":scope > .todo-done .todo-done-text");
  error.textContent = text;
  error.hidden = false;
}

// A decision on a finish corrected since the line showed it was refused: the line takes the finish as it now is, with
// what was typed.
async function showFlagStale(line, message) {
  const id = line.dataset.line;
  const content = await fetchToDo().catch(() => null);
  if (!content) {
    showError(line, message);
    return;
  }
  stillFlagged.delete(id);
  if (!content.getElementById(id)) {
    showDecided(line, { done: message });
    applyToDo(content);
    return;
  }
  const focused = holdsFocus(line);
  const typed = [...line.querySelectorAll(":scope > .todo-panel input")].filter((input) => input.value !== input.defaultValue);
  const flagged = reopenFresh(line, content);
  for (const { name, value } of typed) {
    const input = flagged.querySelector(`:scope > .todo-panel input[name="${name}"]`);
    if (input) input.value = value;
  }
  showError(flagged, message);
  if (focused) takeFocus(flagged.querySelector(".form-error"));
}

async function showFlagUndone(id) {
  const content = await fetchToDo().catch(() => null);
  stillFlagged.delete(id);
  const line = document.getElementById(id);
  if (!line) return;
  const focused = holdsFocus(line);
  line.classList.remove("decided");
  line.querySelector(":scope > .todo-done").hidden = true;
  setOpen(line, false);
  if (content) applyToDo(content);
  if (focused) document.getElementById(id)?.querySelector("[data-toggle]").focus();
}

async function submit(form, submitter) {
  const error = form.querySelector(".form-error");
  const flag = form.closest(".todo-flag");
  const buttons = (flag ?? form).querySelectorAll("button");
  if (flag) decidedUnder.set(flag.dataset.line, filter);
  for (const button of buttons) button.disabled = true;
  try {
    const { ok, answer } = await post(submitter?.getAttribute("formaction") || form.getAttribute("action"), new URLSearchParams(new FormData(form, submitter)));
    if (answer.stale && flag) {
      await showFlagStale(flag, answer.error);
    } else if (!ok) {
      error.textContent = answer.error;
      error.hidden = false;
    } else if (form.matches("[data-inline]")) {
      location.reload();
    } else {
      error.hidden = true;
      if (flag) await showFlagDecided(flag, answer);
      else showDecided(form.closest("[data-line]"), answer);
    }
  } catch {
    error.textContent = todoBody.dataset.notSaved;
    error.hidden = false;
  } finally {
    for (const button of buttons) button.disabled = false;
  }
}

async function undo(line, button) {
  button.disabled = true;
  try {
    const { ok, answer } = await post(line.undo.url, new URLSearchParams(line.undo.fields));
    if (answer.stale) {
      await showFlagStale(line, answer.error);
    } else if (!ok) {
      showError(line, answer.error);
    } else if (line.matches(".todo-flag")) {
      await showFlagUndone(line.dataset.line);
    } else {
      line.classList.remove("decided");
      line.querySelector(":scope > .todo-done").hidden = true;
    }
  } catch {
    line.querySelector(".todo-done-text").textContent = todoBody.dataset.notSaved;
  } finally {
    button.disabled = false;
  }
}

document.addEventListener("click", (event) => {
  const target = event.target.closest("[data-open-dialog], [data-open-details], [data-toggle], [data-open-form], [data-filter], [data-show-round], [data-undo]");
  if (!target) return;
  const line = target.closest("[data-line]");
  if (target.matches("[data-open-dialog]")) {
    document.getElementById(target.dataset.openDialog).showModal();
  } else if (target.matches("[data-open-details]")) {
    document.getElementById(target.dataset.openDetails).open = true;
  } else if (target.matches("[data-toggle]")) {
    setOpen(line, !line.classList.contains("open"));
  } else if (target.matches("[data-open-form]")) {
    openForm(line, target.dataset.openForm);
  } else if (target.matches("[data-filter]")) {
    filter = target.dataset.filter;
    applyFilter();
  } else if (target.matches("[data-show-round]")) {
    filter = target.dataset.showRound;
    applyFilter();
    document.getElementById("todo").scrollIntoView({ block: "nearest" });
  } else if (target.matches("[data-undo]")) {
    undo(line, target);
  }
});

// The browser submits Enter in a field with the form's first button, whatever the field. Without a button of its own, a
// field acts only with the panel's primary one: a stray Enter must not discard or correct.
function decidingButton(form, submitter) {
  const field = document.activeElement;
  if (!field?.matches("input") || !form.contains(field)) return submitter;
  const ownRow = field.closest(".todo-field");
  return ownRow ? ownRow.querySelector("button") : form.querySelector("button.primary");
}

document.addEventListener("submit", (event) => {
  const form = event.target;
  if (!form.matches("[data-decide], [data-inline]")) return;
  event.preventDefault();
  const button = form.matches("[data-decide]") ? decidingButton(form, event.submitter) : event.submitter;
  if (button) submit(form, button);
});

tickClocks();
setInterval(tickClocks, 1000);
if (todoBody) {
  applyFilter();
  setTimeout(refreshToDo, todoRefreshMs);
  addEventListener("hashchange", () => showLine(location.hash.slice(1)));
  if (location.hash) showLine(location.hash.slice(1));
}
