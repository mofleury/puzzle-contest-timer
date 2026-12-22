// The judge page: wires the reducer to IndexedDB, the laptop's API and the screens. A state change that must outlive
// the page is saved before it is shown, so the screen never says recorded before the phone has kept it.

import * as Judge from "./judge.js";
import * as api from "./api.js";
import { openStore } from "./store.js";
import { makeTexts, langs, timeOfDay } from "./i18n.js";
import { makeSender } from "./sender.js";
import { renderApp, renderSignIn, contestView, agoText } from "./view.js";

const root = document.getElementById("app");
const toastBox = document.getElementById("toast");
const allTexts = JSON.parse(document.getElementById("judge-texts").textContent);
const confirmMs = Number(document.body.dataset.confirmMs);

const store = await openStore();
const saved = await store.load();
let state = Judge.initial(saved.judge);
let signIn = saved.signIn;
let contest = saved.contest;
let lang = langs.includes(saved.lang) ? saved.lang : "fr";
let texts = makeTexts(allTexts, lang);
let signedOut = false;
let otherContestDeleted = 0;
let armed = null;
let armedTimer = 0;
let toastTimer = 0;
let form = null;

const fragmentPin = () => new URLSearchParams(location.hash.slice(1)).get("pin");
let pinInFragment = fragmentPin();
const switchingAtLoad = signInToSwitch();
if (signIn && !switchingAtLoad) {
  dropFragment();
} else if (!signIn) {
  form = signInForm(false);
}

// The QR URL opened again in the tab already showing the page changes only the fragment: no reload.
addEventListener("hashchange", () => {
  pinInFragment = fragmentPin();
  if (signInToSwitch()) {
    switchSignIn();
    return;
  }
  if (signIn) {
    dropFragment();
    return;
  }
  if (form && pinInFragment) {
    form = { ...form, needsPin: form.again };
    render();
  }
});

// A QR code with another PIN than the sign-in's is another contest's, or the organizer's new PIN: either way the
// judge scanned it to sign in with it.
function signInToSwitch() {
  return Boolean(signIn && pinInFragment && pinInFragment !== signIn.pin);
}

function switchSignIn() {
  form = signInForm(false);
  submitSignIn(signIn.name, pinInFragment);
}

function signInForm(again) {
  return { again, name: signIn?.name ?? "", pin: "", needsPin: again || !pinInFragment, error: "", busy: false };
}

function dropFragment() {
  if (location.hash) history.replaceState(null, "", location.pathname + location.search);
}

function newId() {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, b => b.toString(16).padStart(2, "0")).join("");
}

function issues() {
  const lines = [];
  if (Judge.laptopUnreachable(state)) lines.push({ text: texts.t("laptop_unreachable") });
  if (otherContestDeleted && !form) {
    lines.push({ text: texts.tn("other_contest_deleted", otherContestDeleted), act: "dismiss_notice", button: texts.t("dismiss") });
  }
  if (signedOut && !form) lines.push({ text: texts.t("signed_out"), act: "signin_again", button: texts.t("sign_in_again") });
  return lines;
}

function ui() {
  return { texts, contest: contestView(contest?.data), name: signIn?.name ?? "", armed, now: Judge.laptopTime(state, Date.now()), issues: issues() };
}

// A render replaces the buttons; one landing between a press and its release would swallow the tap, so it waits.
let pointerDown = false;
let renderPending = false;
document.addEventListener("pointerdown", () => { pointerDown = true; }, true);
for (const type of ["pointerup", "pointercancel"]) {
  document.addEventListener(type, () => {
    pointerDown = false;
    if (renderPending) setTimeout(render, 0);
  }, true);
}

// Replacing the page would scroll it back to the top, and a line coming or going above would move the list under the
// finger. So the bottom of one anchor stays where it was: the finish button or the keypad if in view, else the buttons
// pressed last, else the first anchor in view.
let shownScreen = null;
let pressed = null;
root.addEventListener("pointerdown", event => {
  const buttons = event.target.closest(".actions, [data-waiting]");
  pressed = buttons && anchorId(buttons);
});

function anchorId(el) {
  if (el.matches(".finish, .keypad")) return "fixed";
  if (el.matches(".actions")) return `actions ${el.closest("[data-item]").dataset.item}`;
  return el.dataset.waiting ?? el.dataset.item;
}

function anchorBoxes(main) {
  const anchors = main.querySelectorAll(".finish, .keypad, [data-waiting], [data-item], .actions");
  return new Map([...anchors].map(el => [anchorId(el), el.getBoundingClientRect()]));
}

function renderInPlace(screen, html) {
  const old = shownScreen === screen ? root.querySelector(".main") : null;
  const scrollTop = old?.scrollTop ?? 0;
  const view = old?.getBoundingClientRect();
  const before = old ? anchorBoxes(old) : new Map();
  root.innerHTML = html;
  shownScreen = screen;
  const main = root.querySelector(".main");
  main.scrollTop = scrollTop;
  const after = anchorBoxes(main);
  const inView = id => before.has(id) && after.has(id)
    && before.get(id).bottom > view.top && before.get(id).top < view.bottom;
  const anchor = ["fixed", pressed, ...before.keys()].find(inView);
  if (anchor) main.scrollTop += after.get(anchor).bottom - before.get(anchor).bottom;
}

function render() {
  if (pointerDown) {
    renderPending = true;
    return;
  }
  renderPending = false;
  document.documentElement.lang = lang;
  document.title = texts.t("title");
  if (form) {
    const focused = document.activeElement?.id;
    root.innerHTML = renderSignIn(form, ui());
    if (focused) document.getElementById(focused)?.focus();
    shownScreen = null;
    return;
  }
  renderInPlace(state.screen, renderApp(state, ui()));
}

function tick() {
  const view = ui();
  for (const clock of root.querySelectorAll("[data-clock]")) clock.textContent = timeOfDay(view.now);
  for (const label of root.querySelectorAll("[data-ago]")) label.textContent = agoText(+label.dataset.ago, view);
}
setInterval(tick, 1000);

function toast(text) {
  toastBox.textContent = text;
  toastBox.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { toastBox.hidden = true; }, 2500);
}

// Actions run one at a time, in order. onDone runs once the new state is saved and shown. The root's data-pending is
// the number of actions not yet done: 0 when the screen shows every tap made.
let queue = Promise.resolve();
let pending = 0;
function dispatch(action, onDone = () => {}) {
  root.dataset.pending = ++pending;
  queue = queue.then(async () => {
    try {
      const next = Judge.reduce(state, action);
      if (Judge.persistedChanged(state, next)) {
        try {
          await store.saveJudge(Judge.persisted(next));
        } catch (err) {
          console.error("cannot save on the phone", err);
          toast(texts.t("not_saved"));
          return;
        }
      }
      state = next;
      render();
      onDone(next);
    } finally {
      root.dataset.pending = --pending;
    }
  });
  return queue;
}

function arm(key, act) {
  clearTimeout(armedTimer);
  if (armed === key) {
    armed = null;
    act();
    return;
  }
  armed = key;
  armedTimer = setTimeout(() => { armed = null; render(); }, confirmMs);
  render();
}

// Tells the phone which contest the laptop runs. Another one than the phone's outbox and waiting taps are of is
// deleted, saved before anything is sent. False when that deletion could not be saved: nothing must be sent then.
async function seeContest(contestId) {
  if (typeof contestId !== "string" || contestId === "") return true;
  const deleted = Judge.foreignCount(state, contestId);
  await dispatch({ type: "contest_seen", contestId });
  if (state.contestId !== contestId) return false;
  if (deleted) otherContestDeleted += deleted;
  return true;
}

async function keepContest(reply) {
  if (!reply.body?.data) return;
  if (!await seeContest(reply.body.data.contest_id)) return;
  contest = { data: reply.body.data, dataVersion: reply.body.data_version };
  try {
    await store.saveContest(contest);
  } catch (err) {
    console.error("cannot keep the contest data", err);
  }
  render();
}

// What a reply says of the clocks. taps are those unchecked when the call was made: a measure tells nothing of the taps
// made since.
function measureOf(reply, taps) {
  return { laptopTime: Date.parse(reply.body?.laptop_time), rtt: reply.rtt, phoneAt: reply.phoneAt, taps };
}

async function refreshContest() {
  if (!signIn) return;
  const taps = Judge.unchecked(state);
  let reply;
  try {
    reply = await api.fetchContest(signIn.token);
  } catch {
    await dispatch({ type: "unreachable", at: Date.now() });
    return;
  }
  await dispatch({ type: "clock", ...measureOf(reply, taps) });
  if (reply.status === 401) {
    signedOut = true;
    render();
    return;
  }
  if (reply.status !== 200) return;
  await keepContest(reply);
}

const sender = makeSender({
  retryMs: Number(document.body.dataset.retryMs),
  clock: { setTimeout: (f, ms) => setTimeout(f, ms), clearTimeout: id => clearTimeout(id) },
  ready: () => Boolean(signIn) && !state.sending,
  hasUnsent: () => Judge.unsent(state).length > 0,
  signedOut: () => signedOut,
  visible: () => document.visibilityState === "visible",
  sendOnce,
});
const send = () => sender.send();

// sendOnce sends what is unsent in one batch. True when items queued meanwhile are left to send.
async function sendOnce() {
  const ids = new Set(Judge.unsent(state).map(i => i.id));
  let taken = false;
  await dispatch({ type: "send_started" });
  try {
    taken = await checkAndSend(ids);
  } finally {
    await dispatch({ type: "send_ended" });
  }
  return taken && Judge.unsent(state).some(i => !ids.has(i.id));
}

async function checkAndSend(ids) {
  const itemsToSend = () => Judge.unsent(state).filter(i => ids.has(i.id));
  // An empty batch is the lightest call that measures the clock gap.
  if (Judge.needsCheck(itemsToSend()) && !await sendItems([])) return false;
  const items = itemsToSend();
  // Still unchecked: the phone could not save the check.
  if (Judge.needsCheck(items)) return false;
  return items.length === 0 || sendItems(items);
}

// False when the laptop did not take the batch.
async function sendItems(items) {
  const taps = Judge.unchecked(state);
  let reply;
  try {
    reply = await api.sendBatch(signIn.token, items, contest?.dataVersion ?? "");
  } catch {
    await dispatch({ type: "unreachable", at: Date.now() });
    return false;
  }
  if (reply.status === 401) {
    signedOut = true;
    await dispatch({ type: "clock", ...measureOf(reply, taps) });
    return false;
  }
  if (reply.status !== 200 || !reply.body?.results) {
    await dispatch({ type: "unreachable", at: Date.now() });
    return false;
  }
  const results = reply.body.results;
  if (items.length > 0) signedOut = Object.values(results).some(r => r.status === "signed_out");
  await dispatch({ type: "reply", results, ...measureOf(reply, taps) });
  await keepContest(reply);
  return true;
}

async function submitSignIn(name, pin) {
  form = { ...form, name, pin, busy: true, error: "" };
  render();
  const taps = Judge.unchecked(state);
  let reply;
  try {
    reply = await api.signIn(name, pin);
  } catch {
    form = { ...form, busy: false, error: "signin_unreachable" };
    render();
    return;
  }
  if (reply.status !== 200) {
    const known = ["wrong_pin", "name_missing"];
    const code = reply.body?.error;
    form = { ...form, busy: false, error: known.includes(code) ? `signin_${code}` : "signin_failed" };
    render();
    return;
  }
  if (!await seeContest(reply.body.contest_id)) {
    form = { ...form, busy: false, error: "signin_not_saved" };
    render();
    return;
  }
  await dispatch({ type: "clock", ...measureOf(reply, taps) });
  const next = { token: reply.body.token, judgeId: reply.body.judge_id, name: reply.body.name, contestId: reply.body.contest_id, pin };
  try {
    await store.saveSignIn(next);
  } catch (err) {
    console.error("cannot keep the sign-in", err);
    form = { ...form, busy: false, error: "signin_not_saved" };
    render();
    return;
  }
  signIn = next;
  signedOut = false;
  form = null;
  dropFragment();
  render();
  await refreshContest();
  send();
}

root.addEventListener("submit", event => {
  event.preventDefault();
  const data = new FormData(event.target);
  submitSignIn(String(data.get("name") ?? "").trim(), String(data.get("pin") ?? pinInFragment ?? "").trim());
});

root.addEventListener("input", event => {
  if (form && (event.target.name === "name" || event.target.name === "pin")) form[event.target.name] = event.target.value;
});

async function switchLang() {
  const next = lang === "fr" ? "en" : "fr";
  try {
    await store.saveLang(next);
  } catch (err) {
    console.error("cannot keep the language", err);
  }
  lang = next;
  texts = makeTexts(allTexts, lang);
  render();
}

// The day is the one that puts the typed time closest to near, else near's own: a round may run past midnight. The
// laptop has the same rule.
function parseTimeOfDay(text, near) {
  const m = text.trim().match(/^(\d{1,2})[:h](\d{2})(?::(\d{2}))?$/);
  if (!m || +m[1] > 23 || +m[2] > 59 || +(m[3] ?? 0) > 59) return null;
  const day = new Date(near);
  const onDay = shift =>
    new Date(day.getFullYear(), day.getMonth(), day.getDate() + shift, +m[1], +m[2], +(m[3] ?? 0)).getTime();
  return [onDay(0), onDay(-1), onDay(1)].reduce((closest, time) =>
    Math.abs(time - near) < Math.abs(closest - near) ? time : closest);
}

root.addEventListener("click", event => {
  const el = event.target.closest("[data-act]");
  if (!el) return;
  const t = texts.t;
  const id = el.dataset.id;
  const view = contestView(contest?.data);
  switch (el.dataset.act) {
    case "lang": switchLang(); break;
    case "dismiss_notice": otherContestDeleted = 0; render(); break;
    case "signin_again": form = signInForm(true); render(); break;
    case "signin_cancel": form = null; render(); break;
    case "send": send(); break;
    case "tap": {
      dispatch({ type: "tap", id: newId(), at: Date.now() },
        next => toast(t("toast_tap", { time: timeOfDay(next.waiting.at(-1).tapTime) })));
      break;
    }
    case "open": dispatch({ type: "open_waiting", id }); break;
    case "delete_waiting":
      arm(`delete:${id}`, () => dispatch({ type: "delete_waiting", id }, () => toast(t("toast_deleted"))));
      break;
    case "adjust": dispatch({ type: "adjust", delta: +el.dataset.delta }); break;
    case "undo": dispatch({ type: "undo_adjust" }); break;
    case "set_time": {
      const w = Judge.current(state);
      if (!w) break;
      const typed = prompt(t("time_prompt"), timeOfDay(Judge.timeOf(w)));
      if (typed === null) break;
      const time = parseTimeOfDay(typed, w.tapTime);
      if (time === null) toast(t("toast_unreadable_time"));
      else dispatch({ type: "set_time", time });
      break;
    }
    case "key": dispatch({ type: "key", key: el.dataset.key }); break;
    case "confirm_finish": {
      const w = Judge.current(state);
      const number = +state.draft.number;
      const fixing = state.editing === "fix";
      if (!w) break;
      dispatch({ type: "confirm_finish", id: newId(), cancelId: newId(), at: Date.now() }, () => {
        toast(t(fixing ? "toast_fixed" : "toast_finish", { number, elapsed: view.elapsed(number, Judge.timeOf(w)) }));
        send();
      });
      break;
    }
    case "cancel":
      arm(`cancel:${id}`, () => {
        const f = Judge.finishOf(state, id);
        dispatch({ type: "cancel_finish", of: id, id: newId(), at: Date.now() }, () => {
          toast(t("toast_cancelled", { number: f.number }));
          send();
        });
      });
      break;
    case "fix": dispatch({ type: "fix_open", of: id, returnTo: state.screen }); break;
    case "count_next": dispatch({ type: "count_field", field: "pieces" }); break;
    case "count_field": dispatch({ type: "count_field", field: el.dataset.field }); break;
    case "count_mode": dispatch({ type: "count_mode", mode: el.dataset.mode }); break;
    case "confirm_count": {
      const d = state.draft;
      dispatch({ type: "confirm_count", id: newId(), at: Date.now() }, () => {
        toast(t(`toast_count_${d.mode}`, { number: d.countNumber, pieces: d.pieces }));
        send();
      });
      break;
    }
    case "nav": dispatch({ type: "nav", screen: el.dataset.screen }); break;
  }
});

addEventListener("online", send);
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") send();
});

if (switchingAtLoad) {
  switchSignIn();
} else {
  render();
  if (signIn) refreshContest().then(send);
}

// A secure context: through the tunnel (HTTPS) and on the laptop itself. The local network is plain HTTP, where the
// browser has no service worker.
if (window.isSecureContext && "serviceWorker" in navigator) {
  navigator.serviceWorker.register("/judge/sw.js").catch(err => console.warn("no offline reload", err));
}
