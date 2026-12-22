// The judge page's logic, pure: reduce(state, action) gives the next state. Actions carry the phone's time, a tap is
// put on the laptop's clock once, with the clock gap known then, and every time kept is the laptop's but phoneTapTime.
// Times are epoch milliseconds; gaps are milliseconds, phone minus laptop. What outlives the page is in persisted; the
// rest is the screen.
//
// A tap with no phoneTapTime was recorded by a version of the page that corrected nothing: its times stay as they are.

// Of a gap saved by such a version, or never measured: no reply was awaited longer than twice this.
const unknownGapError = 5000;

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
    clockGapError: saved.clockGapError ?? unknownGapError,
    lastReplyAt: null,
    lastFailAt: null,
    sending: false,
  };
}

export const persisted = s => ({ waiting: s.waiting, outbox: s.outbox, clockGap: s.clockGap,
  clockGapError: s.clockGapError, contestId: s.contestId });

export const persistedChanged = (a, b) => {
  const [before, after] = [persisted(a), persisted(b)];
  return Object.keys(after).some(key => before[key] !== after[key]);
};

// What the phone holds of another contest, or of none it knows: sent to this one, its numbers would land on other
// teams.
export const foreignCount = (s, contestId) => s.contestId !== contestId ? s.waiting.length + s.outbox.length : 0;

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
export const laptopTime = (s, phoneTime) => phoneTime - s.clockGap;
// A tap is unchecked until the clock gap is measured after it, which tells whether the phone's clock moved. A finish is
// sent only once checked, and nothing it says changes after that: the laptop refuses a resend that differs.
const isUnchecked = w => w.phoneTapTime != null && w.nextClockGapError == null;
export const unchecked = s => [...s.waiting, ...s.outbox].filter(isUnchecked).map(w => w.id);
export const needsCheck = items => items.some(isUnchecked);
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
      return { ...initial({ clockGap: s.clockGap, clockGapError: s.clockGapError }), contestId: a.contestId,
        lastFailAt: s.lastFailAt, sending: s.sending };
    case "tap":
      return { ...s, waiting: [...s.waiting, { id: a.id, tapTime: laptopTime(s, a.at), adjustedTime: null,
        phoneTapTime: a.at, clockGap: s.clockGap, clockGapError: s.clockGapError }] };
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
      const tap = s.editing === "fix" ? finishOf(s, w.of) : w;
      const item = { ...stampOf(tap), adjustedTime: w.adjustedTime, clockGap: tap.clockGap ?? s.clockGap,
        id: a.id, kind: "finish", number: +d.number, madeAt: laptopTime(s, a.at), status: "not_sent", flag: null };
      if (s.editing === "fix") {
        // A fix is a cancel of the old finish plus a new finish with the same times, queued together.
        const cancel = { id: a.cancelId, kind: "cancel", of: w.of, forFix: true, madeAt: laptopTime(s, a.at),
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
      const cancel = { id: a.id, kind: "cancel", of: f.id, forFix: false, madeAt: laptopTime(s, a.at),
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
        madeAt: laptopTime(s, a.at), status: "not_sent", flag: null };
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
    case "send_ended":
      return { ...s, sending: false };
    case "unreachable":
      return { ...s, lastFailAt: a.at };
    case "clock":
      return { ...measured(s, a), lastReplyAt: a.phoneAt, lastFailAt: null };
    case "reply": {
      const s2 = measured(s, a);
      return { ...s2, lastReplyAt: a.phoneAt, lastFailAt: null,
        outbox: s2.outbox.map(i => a.results[i.id]
          ? { ...i, status: a.results[i.id].status, flag: a.results[i.id].flag ?? null } : i) };
    }
    default:
      return s;
  }
}

const stampOf = ({ tapTime, phoneTapTime, clockGap, clockGapError, nextClockGap, nextClockGapError }) =>
  ({ tapTime, phoneTapTime, clockGap, clockGapError, nextClockGap, nextClockGapError });

// The laptop stamped its time somewhere in the round trip, so taking the middle is wrong by half of it at most, plus the
// rounding to milliseconds. A less precise measure that does not contradict the gap known says nothing new about it. The
// measure checks the taps made before it was asked for (a.taps). A reply without the laptop's time measures nothing.
function measured(s, a) {
  if (!Number.isFinite(a.laptopTime)) return s;
  const gap = Math.round(a.phoneAt - (a.laptopTime + a.rtt / 2));
  const error = Math.ceil(a.rtt / 2) + 1;
  const check = list => list.some(w => isUnchecked(w) && a.taps.includes(w.id))
    ? list.map(w => isUnchecked(w) && a.taps.includes(w.id) ? { ...w, nextClockGap: gap, nextClockGapError: error } : w)
    : list;
  const checked = { ...s, waiting: check(s.waiting), outbox: check(s.outbox) };
  const saysNothingNew = error > s.clockGapError && Math.abs(gap - s.clockGap) <= s.clockGapError + error;
  return saysNothingNew ? checked : { ...checked, clockGap: gap, clockGapError: error };
}

function openNumber(s, id) {
  return { ...s, screen: "number", editing: id, fixing: null, draft: { ...s.draft, number: "" } };
}

function mapEditing(s, f) {
  if (s.editing === "fix") return { ...s, fixing: f(s.fixing) };
  return { ...s, waiting: s.waiting.map(w => (w.id === s.editing ? f(w) : w)) };
}
