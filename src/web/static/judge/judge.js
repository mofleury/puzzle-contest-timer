// The judge page's logic, pure: reduce(state, action) gives the next state. Times are epoch milliseconds of the
// phone's clock. Only waiting, outbox and clockGap outlive the page (see persisted); the rest is the screen.

export function initial(saved = {}) {
  return {
    waiting: saved.waiting ?? [],
    outbox: saved.outbox ?? [],
    contestId: saved.contestId ?? null,
    screen: "finish",
    editing: null,
    fixing: null,
    draft: { number: "", countNumber: "", pieces: "", mode: "placed", field: "number" },
    clockGap: saved.clockGap ?? 0,
    lastReplyAt: null,
    lastFailAt: null,
    sending: false,
  };
}

export const persisted = s => ({ waiting: s.waiting, outbox: s.outbox, clockGap: s.clockGap, contestId: s.contestId });

export const persistedChanged = (a, b) =>
  a.waiting !== b.waiting || a.outbox !== b.outbox || a.clockGap !== b.clockGap || a.contestId !== b.contestId;

// What the phone holds of another contest: it can never be sent, and sent to this one its numbers would land on
// other teams. A phone that knows no contest yet (kept before contests had an ID) adopts this one and keeps its items.
export const foreignCount = (s, contestId) =>
  s.contestId !== null && s.contestId !== contestId ? s.waiting.length + s.outbox.length : 0;

const unsentStatuses = ["not_sent", "signed_out"];
export const unsent = s => s.outbox.filter(i => unsentStatuses.includes(i.status));
export const finishOf = (s, id) => s.outbox.find(i => i.kind === "finish" && i.id === id);
export const cancelOf = (s, id) => s.outbox.find(i => i.kind === "cancel" && i.of === id);
export const isCancelled = (s, id) => cancelOf(s, id) !== undefined;
export const timeOf = w => w.adjustedTime ?? w.tapTime;
export const current = s => (s.editing === "fix" ? s.fixing : s.waiting.find(w => w.id === s.editing));
export const oldestWaiting = s => [...s.waiting].sort((a, b) => a.tapTime - b.tapTime)[0];
export const liveFinishFor = (s, number, except = null) => s.outbox.find(i =>
  i.kind === "finish" && i.number === number && i.id !== except && !isCancelled(s, i.id));
// Beyond this gap the phone asks for automatic date and time; the laptop accepts finishes within it.
const maxClockGapMs = 1000;
export const clockOff = s => Math.abs(s.clockGap) > maxClockGapMs;
export const clockGapSeconds = s => Math.round(Math.abs(s.clockGap) / 1000);
// The last contact failed (no reply, too late, or not from the app) and none came back since.
export const laptopUnreachable = s => s.lastFailAt !== null;
export const latestCountFor = (s, number) => s.outbox.findLast(i => i.kind === "count" && i.number === number);
export const isReplaced = (s, count) => latestCountFor(s, count.number) !== count;

const maxDigits = { number: 4, countNumber: 4, pieces: 5 };

export function reduce(s, a) {
  const d = s.draft;
  switch (a.type) {
    case "contest_seen":
      if (s.contestId === a.contestId) return s;
      if (s.contestId === null) return { ...s, contestId: a.contestId };
      return { ...initial({ clockGap: s.clockGap }), contestId: a.contestId, lastFailAt: s.lastFailAt };
    case "tap":
      return { ...s, waiting: [...s.waiting, { id: a.id, tapTime: a.at, adjustedTime: null }] };
    case "open_waiting":
      return openNumber(s, a.id);
    case "delete_waiting": {
      const s2 = { ...s, waiting: s.waiting.filter(w => w.id !== a.id) };
      return s.editing === a.id ? { ...s2, screen: "finish", editing: null } : s2;
    }
    case "adjust":
      return mapEditing(s, w => ({ ...w, adjustedTime: timeOf(w) + a.delta }));
    case "set_time":
      return mapEditing(s, w => ({ ...w, adjustedTime: a.time }));
    case "undo_adjust":
      return mapEditing(s, w => ({ ...w, adjustedTime: null }));
    case "key": {
      const field = s.screen === "number" ? "number" : (d.field === "number" ? "countNumber" : "pieces");
      let v = d[field];
      if (a.key === "⌫") v = v.slice(0, -1);
      else if (v.length < maxDigits[field]) v = (v + a.key).replace(/^0+(?=\d)/, "");
      return { ...s, draft: { ...d, [field]: v } };
    }
    case "count_field":
      return { ...s, draft: { ...d, field: a.field } };
    case "count_mode":
      return { ...s, draft: { ...d, mode: a.mode } };
    case "confirm_finish": {
      const w = current(s);
      if (!w || !(+d.number > 0)) return s;
      const item = { id: a.id, kind: "finish", number: +d.number, tapTime: w.tapTime,
        adjustedTime: w.adjustedTime, clockGap: s.clockGap, madeAt: a.at, status: "not_sent", flag: null };
      if (s.editing === "fix") {
        // A fix is a cancel of the old finish plus a new finish with the same judge tap time, queued together.
        const cancel = { id: a.cancelId, kind: "cancel", of: w.of, forFix: true, madeAt: a.at,
          status: "not_sent", flag: null };
        return { ...s, outbox: [...s.outbox, cancel, item], fixing: null, editing: null, screen: w.returnTo,
          draft: { ...d, number: "" } };
      }
      const s2 = { ...s, waiting: s.waiting.filter(x => x.id !== w.id), outbox: [...s.outbox, item],
        editing: null, screen: "finish", draft: { ...d, number: "" } };
      const next = oldestWaiting(s2);
      return next ? openNumber(s2, next.id) : s2;
    }
    case "cancel_finish": {
      const f = finishOf(s, a.of);
      if (!f || isCancelled(s, a.of)) return s;
      const cancel = { id: a.id, kind: "cancel", of: f.id, forFix: false, madeAt: a.at,
        status: "not_sent", flag: null };
      return { ...s, outbox: [...s.outbox, cancel] };
    }
    case "fix_open": {
      const f = finishOf(s, a.of);
      if (!f || isCancelled(s, a.of)) return s;
      return { ...s, screen: "number", editing: "fix",
        fixing: { of: f.id, tapTime: f.tapTime, adjustedTime: f.adjustedTime, returnTo: a.returnTo },
        draft: { ...d, number: String(f.number) } };
    }
    case "confirm_count": {
      if (!(+d.countNumber > 0) || d.pieces === "") return s;
      const item = { id: a.id, kind: "count", number: +d.countNumber, mode: d.mode, pieces: +d.pieces,
        madeAt: a.at, status: "not_sent", flag: null };
      return { ...s, outbox: [...s.outbox, item],
        draft: { ...d, countNumber: "", pieces: "", field: "number" } };
    }
    case "nav": {
      if (a.screen === "back") {
        return { ...s, screen: s.fixing ? s.fixing.returnTo : "finish", editing: null, fixing: null };
      }
      return { ...s, screen: a.screen, editing: a.screen === "number" ? s.editing : null,
        fixing: a.screen === "number" ? s.fixing : null };
    }
    case "send_started":
      return { ...s, sending: true };
    case "send_failed":
      return { ...s, sending: false, lastFailAt: a.at };
    case "unreachable":
      return { ...s, lastFailAt: a.at };
    case "clock":
      return { ...s, clockGap: clockGap(s, a), lastReplyAt: a.phoneAt, lastFailAt: null };
    case "reply":
      return { ...s, sending: false, lastReplyAt: a.phoneAt, lastFailAt: null, clockGap: clockGap(s, a),
        outbox: s.outbox.map(i => a.results[i.id]
          ? { ...i, status: a.results[i.id].status, flag: a.results[i.id].flag ?? null } : i) };
    default:
      return s;
  }
}

// The laptop stamped its time about half the round trip before the phone got the reply. A reply without the laptop's
// time measures nothing.
const clockGap = (s, a) =>
  Number.isFinite(a.laptopTime) ? Math.round(a.phoneAt - (a.laptopTime + a.rtt / 2)) : s.clockGap;

function openNumber(s, id) {
  return { ...s, screen: "number", editing: id, fixing: null, draft: { ...s.draft, number: "" } };
}

function mapEditing(s, f) {
  if (s.editing === "fix") return { ...s, fixing: f(s.fixing) };
  return { ...s, waiting: s.waiting.map(w => (w.id === s.editing ? f(w) : w)) };
}
