// The judge page's screens as HTML strings: renderApp(state, ui) and renderSignIn(form, ui). Pure: everything shown
// comes in through the arguments; taps reach app.js through data-act attributes. Every text from data is escaped.

import * as Judge from "./judge.js";
import { esc, timeOfDay, duration } from "./i18n.js";

const parseTime = iso => (iso ? Date.parse(iso) : null);

// Lookups in the contest data the laptop sent (null before the first reply).
export function contestView(data) {
  const teams = new Map((data?.teams ?? []).map(team => [team.number, team]));
  const rounds = new Map((data?.rounds ?? []).map(round => [round.id, round]));
  const team = number => teams.get(number) ?? null;
  const round = id => rounds.get(id) ?? null;
  const roundOf = number => round(team(number)?.round_id);
  // Elapsed from the round's start, else the time of day.
  const elapsed = (number, time) => {
    const start = parseTime(roundOf(number)?.start);
    return start != null && time >= start ? duration((time - start) / 1000) : timeOfDay(time);
  };
  const limitEnd = r => {
    const start = parseTime(r?.start);
    return start == null ? null : start + r.time_limit_seconds * 1000;
  };
  return { team, round, roundOf, elapsed, limitEnd };
}

export function renderSignIn(form, ui) {
  const { t } = ui.texts;
  return `
    <div class="signin">
      <div class="signin-head">
        <h1>${esc(t("signin_title"))}</h1>
        ${langButton(ui)}
      </div>
      ${form.again ? `<p class="note">${esc(t("signin_again_help"))}</p>` : ""}
      <form data-form="signin">
        <label>${esc(t("signin_name"))}
          <input id="signin-name" name="name" autocomplete="name" maxlength="60" value="${esc(form.name)}"
            placeholder="${esc(t("signin_name_placeholder"))}">
        </label>
        ${form.needsPin ? `<label>${esc(t("signin_pin"))}
          <input id="signin-pin" name="pin" inputmode="numeric" autocomplete="off" maxlength="12" value="${esc(form.pin)}"
            placeholder="${esc(t("signin_pin_placeholder"))}">
        </label>` : ""}
        <p class="signin-error" role="alert">${form.error ? esc(t(form.error)) : ""}</p>
        <button class="primary" type="submit" ${form.busy ? "disabled" : ""}>${esc(t("signin_button"))}</button>
        ${form.again ? `<button type="button" data-act="signin_cancel">${esc(t("back"))}</button>` : ""}
      </form>
    </div>`;
}

export function renderApp(s, ui) {
  const { t } = ui.texts;
  const body = s.screen === "number" && Judge.current(s) ? numberScreen(s, ui)
    : s.screen === "count" ? countScreen(s, ui)
    : s.screen === "list" ? listScreen(s, ui)
    : finishScreen(s, ui);
  const issues = ui.issues.map(issue => `<div class="issue">
      <span>${esc(issue.text)}</span>${issue.act ? ` <button data-act="${issue.act}">${esc(issue.button)}</button>` : ""}
    </div>`).join("");
  const onFinish = s.screen === "finish" || s.screen === "number";
  const tabs = [
    ["finish", s.waiting.length ? t("nav_finish_waiting", { n: s.waiting.length }) : t("nav_finish"), onFinish],
    ["count", t("nav_count"), s.screen === "count"],
    ["list", t("nav_list"), s.screen === "list"],
  ];
  return `
    ${header(s, ui)}
    <main class="main">${body}</main>
    ${issues ? `<div class="issues">${issues}</div>` : ""}
    <nav class="tabs">${tabs.map(([screen, label, on]) =>
      `<button data-act="nav" data-screen="${screen}" class="${on ? "on" : ""}">${esc(label)}</button>`).join("")}</nav>`;
}

function langButton(ui) {
  const { t } = ui.texts;
  return `<button class="lang" data-act="lang" aria-label="${esc(t("switch_lang"))}">${esc(t("switch_lang_short"))}</button>`;
}

function header(s, ui) {
  const { t, tn } = ui.texts;
  const n = Judge.unsent(s).length;
  return `
    <header class="top">
      <div class="who">
        <div class="clock" data-clock>${timeOfDay(ui.now)}</div>
        <div class="name">${esc(t("judge", { name: ui.name }))}</div>
      </div>
      ${n ? `<button class="pill warn" data-act="send">${esc(tn("not_sent", n))}</button>`
        : `<span class="pill ok">${esc(t("all_sent"))}</span>`}
      ${langButton(ui)}
    </header>`;
}

function finishScreen(s, ui) {
  const { t } = ui.texts;
  const waiting = [...s.waiting].sort((a, b) => a.tapTime - b.tapTime);
  const recent = s.outbox.filter(i => i.kind !== "cancel").slice(-3).reverse();
  return `
    <button class="finish" data-act="tap">${esc(t("finish_button"))}<small>${esc(t("finish_hint"))}</small></button>
    <h2>${esc(t("waiting_title", { n: waiting.length }))}</h2>
    ${waiting.length ? waiting.map(w => waitingRow(w, ui)).join("") : `<p class="empty">${esc(t("no_waiting"))}</p>`}
    <h2>${esc(t("last_title"))}</h2>
    ${recent.length ? recent.map(i => itemRow(s, i, ui)).join("") : `<p class="empty">${esc(t("nothing"))}</p>`}
    ${s.outbox.length > 3 ? `<button class="wide" data-act="nav" data-screen="list">${esc(t("see_all"))}</button>` : ""}`;
}

function ago(tapTime, ui) {
  return `<span data-ago="${tapTime}">${esc(agoText(tapTime, ui))}</span>`;
}

export function agoText(tapTime, ui) {
  const seconds = Math.max(0, Math.round((ui.now - tapTime) / 1000));
  return seconds < 60 ? ui.texts.t("ago_seconds", { n: seconds })
    : ui.texts.t("ago_minutes", { n: Math.floor(seconds / 60) });
}

function waitingRow(w, ui) {
  const { t } = ui.texts;
  const armed = ui.armed === `delete:${w.id}`;
  return `<div class="row waiting" data-waiting="${esc(w.id)}">
    <div class="grow" data-act="open" data-id="${esc(w.id)}">
      <div class="big">${timeOfDay(Judge.timeOf(w))}${w.adjustedTime != null
        ? ` <span class="small">(${esc(t("tapped_at", { time: timeOfDay(w.tapTime) }))})</span>` : ""}</div>
      <div class="small">${ago(w.tapTime, ui)}</div>
    </div>
    <button data-act="open" data-id="${esc(w.id)}"><b>${esc(t("number_button"))}</b></button>
    <button class="${armed ? "armed" : "danger"}" data-act="delete_waiting" data-id="${esc(w.id)}"
      aria-label="${esc(t("delete_waiting_label"))}">${armed ? esc(t("confirm_delete")) : "🗑"}</button>
  </div>`;
}

function itemRow(s, i, ui) {
  const { t } = ui.texts;
  const contest = ui.contest;
  const team = contest.team(i.number);
  const names = team ? esc(team.names) : esc(t("not_in_list"));
  let what;
  let gone = "";
  if (i.kind === "finish") {
    const cancel = Judge.cancelOf(s, i.id);
    if (cancel) gone = cancel.forFix ? t("fixed") : t("cancelled");
    const time = Judge.timeOf(i);
    what = `<div class="big">${i.number} · ${esc(contest.elapsed(i.number, time))}</div>
      <div class="small">${names} · ${timeOfDay(time)}${i.adjustedTime != null ? ` (${esc(t("adjusted"))})` : ""}</div>`;
  } else {
    if (Judge.isReplaced(s, i)) gone = t("replaced");
    what = `<div class="big">${esc(t(`count_row_${i.mode}`, { number: i.number, pieces: i.pieces }))}</div>
      <div class="small">${names} · ${esc(t("counted_at", { time: timeOfDay(i.madeAt) }))}</div>`;
  }
  const live = i.kind === "finish" && !gone;
  // The phone's clock is no mistake of the judge's: said calmly, as a finish that is sent.
  const isClockDoubt = i.flag?.code === "uncertain";
  const status = isClockDoubt ? "sent" : i.status;
  const armed = ui.armed === `cancel:${i.id}`;
  return `<div class="row item ${gone ? "gone" : ""}" data-item="${esc(i.id)}">
    <div class="grow">${what}</div>
    <div class="marks">
      <span class="badge b-${esc(status)}">${esc(t(`status_${status}`))}</span>
      ${gone ? `<span class="small">${esc(gone)}</span>` : ""}
    </div>
    ${i.flag ? `<div class="flag ${isClockDoubt ? "calm" : ""}">${isClockDoubt ? "" : "⚑ "}${esc(flagText(i.flag, ui))}</div>` : ""}
    ${i.status === "error" || i.status === "invalid" ? `<div class="flag">${esc(t("error_line"))}</div>` : ""}
    ${live ? `<div class="actions">
      <button data-act="fix" data-id="${esc(i.id)}">${esc(t("fix"))}</button>
      <button class="${armed ? "armed" : "danger"}" data-act="cancel" data-id="${esc(i.id)}">${
        esc(armed ? t("confirm_delete") : t("delete"))}</button></div>` : ""}
  </div>`;
}

export function flagText(flag, ui) {
  const { t } = ui.texts;
  const round = ui.contest.round(flag.round_id)?.name ?? flag.round_id;
  const time = flag.time ? timeOfDay(Date.parse(flag.time)) : "";
  const other = flag.other;
  const by = !other ? "" : other.mine ? t("by_me") : other.by_organizer ? t("by_organizer") : other.judge_name;
  const otherTime = other?.time ? timeOfDay(Date.parse(other.time)) : "";
  switch (flag.code) {
    case "unknown":
      return t("flag_unknown", { number: flag.number });
    case "dup":
      return t("flag_dup", { number: flag.number, judge: by, time: otherTime });
    case "late":
      return t("flag_late", { round, elapsed: duration(flag.elapsed_seconds), limit: duration(flag.time_limit_seconds) });
    case "early":
      return flag.limit_end ? t("flag_early", { round, time: timeOfDay(Date.parse(flag.limit_end)) })
        : t("flag_early_not_started", { round });
    case "beforeStart":
      return t("flag_before_start", { round, time: flag.start ? timeOfDay(Date.parse(flag.start)) : "" });
    case "uncertain":
      return t("flag_uncertain");
    case "hasFinish":
      return t("flag_has_finish", { number: flag.number, judge: by, time: otherTime });
    case "counted":
      return t(`flag_counted_${other?.mode === "remaining" ? "remaining" : "placed"}`,
        { number: flag.number, judge: by, pieces: other?.pieces ?? "?" });
    default:
      return t("flag_other", { code: flag.code, time });
  }
}

function numberScreen(s, ui) {
  const { t, tn } = ui.texts;
  const contest = ui.contest;
  const w = Judge.current(s);
  const fixing = s.editing === "fix";
  const num = s.draft.number;
  const team = num ? contest.team(+num) : null;
  const others = s.waiting.length - (fixing ? 0 : 1);
  const mine = num ? Judge.liveFinishFor(s, +num, fixing ? w.of : null) : null;
  const old = fixing ? Judge.finishOf(s, w.of) : null;
  const reason = !num ? "" : !team ? "reason_unknown" : mine ? "reason_finished" : "";
  const armed = ui.armed === `delete:${w.id}`;
  const round = contest.round(team?.round_id)?.name ?? "";
  const teamText = !num ? `<span class="hint">${esc(t("type_number"))}</span>`
    : teamLines(team, reason, t("round_elapsed", { round, elapsed: contest.elapsed(+num, Judge.timeOf(w)) }), ui);
  return `
    <div class="entry-head">
      <button data-act="nav" data-screen="back">${esc(t("back"))}</button>
      <div class="small grow">${fixing ? esc(t("fixing", { number: old.number, time: timeOfDay(Judge.timeOf(old)) }))
        : others > 0 ? esc(tn("others_waiting", others)) : ""}</div>
      <button class="finish-mini" data-act="tap">${esc(t("finish_mini"))}</button>
    </div>
    <div class="tap-time">
      <div class="big">${timeOfDay(Judge.timeOf(w))}</div>
      <div class="small">${w.adjustedTime != null
        ? `${esc(t("adjusted_from", { time: timeOfDay(w.tapTime) }))} · <button class="link" data-act="undo">${esc(t("undo"))}</button>`
        : ago(w.tapTime, ui)}</div>
    </div>
    <div class="adjust">
      <button data-act="adjust" data-delta="-5000">${esc(t("minus_5s"))}</button>
      <button data-act="adjust" data-delta="-1000">${esc(t("minus_1s"))}</button>
      <button data-act="adjust" data-delta="1000">${esc(t("plus_1s"))}</button>
      <button data-act="set_time">${esc(t("type_time"))}</button>
    </div>
    <div class="display focus" data-display="number">${esc(num) || "&nbsp;"}</div>
    <div class="team">${teamText}</div>
    ${keypad("confirm_finish", fixing ? t("save_fix") : reason ? t("confirm_anyway") : t("confirm"), !(+num > 0))}
    <div class="warns">
      ${num && !team ? `<div class="warnbox">${esc(t("unknown_warning", { number: num }))}</div>` : ""}
      ${mine ? `<div class="warnbox">${esc(t("already_warning", { number: num, time: timeOfDay(Judge.timeOf(mine)) }))}</div>` : ""}
    </div>
    ${fixing ? `<p class="small center">${esc(t("fix_note", { number: old.number }))}</p>`
      : `<div class="center"><button class="${armed ? "armed" : "danger"}" data-act="delete_waiting" data-id="${esc(w.id)}">${
        esc(armed ? t("delete_tap_confirm") : t("delete_tap"))}</button></div>`}`;
}

// A reason to check before confirming takes the place of the detail, so the line keeps its height.
function teamLines(team, reason, detail, ui) {
  return `${team ? `<div class="names">${esc(team.names)}</div>` : ""}
    ${reason ? `<div class="reason">${esc(ui.texts.t(reason))}</div>` : `<div class="small">${esc(detail)}</div>`}`;
}

function countScreen(s, ui) {
  const { t } = ui.texts;
  const contest = ui.contest;
  const d = s.draft;
  const number = +d.countNumber;
  const team = d.countNumber ? contest.team(number) : null;
  const round = team ? contest.round(team.round_id) : null;
  const limitEnd = round ? contest.limitEnd(round) : null;
  const notStarted = round && limitEnd == null;
  const early = limitEnd != null && ui.now < limitEnd;
  const finished = d.countNumber ? Judge.liveFinishFor(s, number) : null;
  const counted = d.countNumber ? Judge.latestCountFor(s, number) : null;
  const derived = round && d.pieces !== "" ? round.piece_total - +d.pieces : null;
  const recent = s.outbox.filter(i => i.kind === "count").slice(-3).reverse();
  const reason = !d.countNumber ? "" : !team ? "reason_unknown" : finished ? "reason_finished"
    : counted ? "reason_counted" : notStarted ? "reason_not_started" : early ? "reason_early" : "";
  const other = d.mode === "placed" ? "remaining" : "placed";
  const teamText = !d.countNumber ? ""
    : teamLines(team, reason, t("round_pieces", { round: round?.name ?? "", pieces: round?.piece_total ?? "?" }), ui);
  return `
    <div class="display ${d.field === "number" ? "focus" : ""}" data-act="count_field" data-field="number" data-display="count-number">${
      esc(d.countNumber) || `<span class="hint">${esc(t("number_placeholder"))}</span>`}</div>
    <div class="team">${teamText}</div>
    <div class="toggle">
      <button data-act="count_mode" data-mode="placed" class="${d.mode === "placed" ? "on" : ""}">${esc(t("placed"))}</button>
      <button data-act="count_mode" data-mode="remaining" class="${d.mode === "remaining" ? "on" : ""}">${esc(t("remaining"))}</button>
    </div>
    <div class="display ${d.field === "pieces" ? "focus" : ""}" data-act="count_field" data-field="pieces" data-display="pieces">${
      esc(d.pieces) || `<span class="hint">${esc(t(`pieces_placeholder_${d.mode}`))}</span>`}</div>
    <div class="derived small">${derived != null
      ? esc(t(`derived_${other}`, { pieces: derived, total: round.piece_total })) : ""}</div>
    ${d.field === "number"
      ? keypad("count_next", t("next"), !(number > 0))
      : keypad("confirm_count", reason ? t("confirm_anyway") : t("confirm"), !(number > 0) || d.pieces === "")}
    <div class="warns">
      ${d.countNumber && !team ? `<div class="warnbox">${esc(t("unknown_warning", { number: d.countNumber }))}</div>` : ""}
      ${notStarted ? `<div class="warnbox">${esc(t("not_started_warning", { round: round.name }))}</div>` : ""}
      ${early ? `<div class="warnbox">${esc(t("early_warning", { round: round.name, time: timeOfDay(limitEnd) }))}</div>` : ""}
      ${finished ? `<div class="warnbox">${esc(t("has_finish_warning", { number }))}</div>` : ""}
      ${counted ? `<div class="warnbox">${esc(t(`counted_warning_${counted.mode}`, { number, pieces: counted.pieces }))}</div>` : ""}
    </div>
    <h2>${esc(t("last_counts"))}</h2>
    ${recent.length ? recent.map(i => itemRow(s, i, ui)).join("") : `<p class="empty">${esc(t("no_count"))}</p>`}`;
}

function listScreen(s, ui) {
  const { t, tn } = ui.texts;
  const items = s.outbox.filter(i => i.kind !== "cancel").reverse();
  const n = Judge.unsent(s).length;
  return `
    <p class="small">${esc(t("list_intro"))}${n ? ` <b>${esc(tn("list_unsent", n))}</b>` : ""}</p>
    <h2>${esc(t("recorded_title", { n: items.length }))}</h2>
    ${items.length ? items.map(i => itemRow(s, i, ui)).join("") : `<p class="empty">${esc(t("list_empty"))}</p>`}`;
}

function keypad(confirmAct, label, disabled) {
  const keys = ["1", "2", "3", "4", "5", "6", "7", "8", "9", "⌫", "0"];
  return `<div class="keypad">${keys.map(k => `<button data-act="key" data-key="${k}">${k}</button>`).join("")}
    <button class="confirm" data-act="${confirmAct}" ${disabled ? "disabled" : ""}>${esc(label)}</button></div>`;
}
