// The laptop's judge API: sign-in, contest data, batch. Each call resolves to {status, body, rtt, phoneAt} for a
// reply from the app, and throws when the laptop cannot be reached in time or something else answered (such as a
// tunnel's error page): only replies carrying the app header are read.

const appHeader = "X-Puzzle-Timer";
// A network that swallows requests would otherwise hold a send, and every send after it, for minutes.
const replyTimeoutMs = 10000;

async function call(path, { method = "GET", token = "", body } = {}) {
  const headers = { "ngrok-skip-browser-warning": "1" };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const sentAt = Date.now();
  const abort = new AbortController();
  const timer = setTimeout(() => abort.abort(), replyTimeoutMs);
  try {
    const res = await fetch(path, {
      method, headers, cache: "no-store", signal: abort.signal,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const phoneAt = Date.now();
    if (res.headers.get(appHeader) !== "1") throw new Error(`not from the app: HTTP ${res.status}`);
    let json = null;
    try { json = await res.json(); } catch { json = null; }
    return { status: res.status, body: json, rtt: phoneAt - sentAt, phoneAt };
  } finally {
    clearTimeout(timer);
  }
}

export const signIn = (name, pin) => call("/api/judge/sign-in", { method: "POST", body: { name, pin } });

export const fetchContest = token => call("/api/judge/contest", { token });

export const sendBatch = (token, items, dataVersion) =>
  call("/api/judge/batch", { method: "POST", token, body: { items: items.map(toWire), data_version: dataVersion } });

const iso = ms => new Date(ms).toISOString();

export function toWire(item) {
  switch (item.kind) {
    case "finish":
      return { id: item.id, kind: "finish", number: item.number, tap_time: iso(item.tapTime),
        adjusted_time: item.adjustedTime == null ? "" : iso(item.adjustedTime), clock_gap_ms: item.clockGap };
    case "cancel":
      return { id: item.id, kind: "cancel", finish_id: item.of };
    case "count":
      return { id: item.id, kind: "count", number: item.number, pieces: item.pieces, mode: item.mode,
        counted_at: iso(item.madeAt) };
  }
  throw new Error(`unknown item kind ${item.kind}`);
}
