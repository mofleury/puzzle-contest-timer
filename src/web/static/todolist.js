// The to-do list's rules, pure: reduce(state, event) gives the next state. The lists fetched are merged into the one
// shown: a line the organizer has open, or has decided, stays where it is as it is, until the page is reloaded; any
// other is taken afresh.
//
// A fetched list is { request, lines }, requests being numbered in the order they were sent. A line fetched is
// { id, round, element, text, lines }: element is what the page shows it with, never looked into here; text and lines
// are a group's, whose lines are its teams with no result.

// decisions, by line: the filter it was last decided under, and what the last decision did when it left the flag open.
export const initial = (lines) => ({
  filter: "all",
  latest: { request: 0, lines },
  decisions: {},
  lines: lines.map((line) => untouched(line, {})),
});

export function find(lines, id) {
  for (const line of lines) {
    const found = line.id === id ? line : find(line.lines, id);
    if (found) return found;
  }
}

export const isShown = (s, line) => s.filter === "all" || line.round === s.filter || s.decisions[line.id]?.under === s.filter;

// Any event may bring the list fetched after what it tells of: the lines take what it says once the event is applied.
// Without one they stay as they are.
export function reduce(s, event) {
  if (!event.list) return applied(s, event);
  // Answers can arrive out of order: a list asked for before a decision never replaces one asked for after it.
  const latest = event.list.request > s.latest.request ? event.list : s.latest;
  const next = applied({ ...s, latest }, event);
  return { ...next, lines: merged(next.lines, latest.lines, next.decisions) };
}

function applied(s, a) {
  switch (a.type) {
    case "refreshed":
      return s;
    case "filter_chosen":
      return { ...s, filter: a.filter };
    case "toggled":
      return changed(s, a.id, (line) => ({ open: !line.open }));
    case "form_toggled":
      return changed(s, a.id, (line) => ({ open: line.open !== a.form && a.form }));
    case "address_opened": {
      const line = s.lines.find((l) => l.id === a.id);
      if (!line) return s;
      const all = { ...s, filter: "all" };
      return isKept(line) ? all : changed(all, a.id, () => ({ open: true }));
    }
    case "decision_sent":
      return remembered(s, a.id, { under: s.filter });
    // A flag is decided once the list fetched after the decision no longer holds it, or when there is no such list.
    case "decided": {
      const fresh = a.list && find(s.latest.lines, a.id);
      if (!fresh) return settled(s, a.id, a.done, a.undo);
      return reopened(remembered(s, a.id, { message: a.stillFlagged, undo: a.undo }), fresh);
    }
    // Refused: the report changed since the line showed it.
    case "stale": {
      const fresh = find(s.latest.lines, a.id);
      return fresh ? reopened(forgotten(s, a.id), fresh) : settled(s, a.id, a.error, null);
    }
    case "undone":
      return changed(forgotten(s, a.id), a.id, () => untouchedState);
    case "undo_failed":
      return changed(s, a.id, () => ({ message: a.error }));
    default:
      throw new Error(`unknown event ${a.type}`);
  }
}

// open is true, or the form shown for a line with several.
const untouchedState = { open: false, decided: false, message: null, undo: null };

const untouched = (fresh, decisions) => ({
  ...fresh,
  ...untouchedState,
  message: decisions[fresh.id]?.message ?? null,
  undo: decisions[fresh.id]?.undo ?? null,
  lines: fresh.lines.map((line) => untouched(line, decisions)),
});

const isKept = (line) => Boolean(line.open) || line.decided || line.lines.some(isKept);

const changedIn = (lines, id, change) => lines.map((line) =>
  line.id === id ? { ...line, ...change(line) } : { ...line, lines: changedIn(line.lines, id, change) });
const changed = (s, id, change) => ({ ...s, lines: changedIn(s.lines, id, change) });

const remembered = (s, id, what) => ({ ...s, decisions: { ...s.decisions, [id]: { ...s.decisions[id], ...what } } });
const forgotten = (s, id) => remembered(s, id, { message: null, undo: null });

const settled = (s, id, message, undo) => changed(s, id, () => ({ open: false, decided: true, message, undo }));
const reopened = (s, fresh) => changed(s, fresh.id, () => ({ ...untouched(fresh, s.decisions), open: true }));

// A kept line that is no longer to do, or a flag that a decision may have moved to another round, stays after the line
// it followed; the others are in the order fetched.
function merged(old, fresh, decisions) {
  const freshById = new Map(fresh.map((line) => [line.id, line]));
  const staying = old.filter((line) => freshById.has(line.id) || isKept(line));
  const staysInPlace = (line) => !freshById.has(line.id) || decisions[line.id]?.under !== undefined;
  const heldIds = new Set(staying.filter(staysInPlace).map((line) => line.id));
  const order = [...freshById.keys()].filter((id) => !heldIds.has(id));
  staying.forEach(({ id }, i) => {
    if (heldIds.has(id)) order.splice(order.indexOf(staying[i - 1]?.id) + 1, 0, id);
  });
  const keptById = new Map(old.filter(isKept).map((line) => [line.id, line]));
  return order.map((id) => {
    const kept = keptById.get(id);
    const line = freshById.get(id);
    if (!kept) return untouched(line, decisions);
    return { ...kept, text: line?.text ?? kept.text, lines: merged(kept.lines, line?.lines ?? [], decisions) };
  });
}
