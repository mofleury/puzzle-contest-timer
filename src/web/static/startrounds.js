// The start dialog's rules, pure. Its rows are the rounds waiting when it opened and stay so: a round that starts or
// goes elsewhere keeps its row, which no longer counts; one added since comes at the next opening.
//
// The rounds fetched are { contest, rounds: [{ id, name, teams, limit, stage, start }], shared: [{ name, rounds }] }.

const isWaiting = (round) => round.stage === "waiting";

export const severalWaiting = (data) => data.rounds.filter(isWaiting).length > 1;

// locked is the round of the card the dialog opens from, { id, name }, or null from the page's link.
export function opened(data, locked) {
  const rounds = [
    ...(locked ? [data.rounds.find((round) => round.id === locked.id) ?? { ...locked, stage: "gone" }] : []),
    ...data.rounds.filter((round) => isWaiting(round) && round.id !== locked?.id),
  ];
  const rows = rounds.map((round) => ({ ...round, locked: round.id === locked?.id, ticked: round.id === locked?.id }));
  return { data, rows };
}

// A row loses its tick with its round: were the round to wait again, it would have to be chosen again.
export function followed(s, data) {
  const rows = s.rows.map((row) => {
    const now = data.rounds.find((round) => round.id === row.id) ?? { stage: "gone" };
    return { ...row, ...now, ticked: row.ticked && (row.locked || isWaiting(now)) };
  });
  return { data, rows };
}

export const ticked = (s, id, on) => ({
  ...s,
  rows: s.rows.map((row) => (row.id === id && !row.locked && canStart(row) ? { ...row, ticked: on } : row)),
});

export const canStart = isWaiting;

export const starting = (s) => s.rows.filter((row) => row.ticked && canStart(row));

// Who is in a round about to start and also in another one about to start or running, with these rounds.
export function shared(s) {
  const ids = new Set(starting(s).map((row) => row.id));
  const atOnce = s.data.rounds.filter((round) => ids.has(round.id) || round.stage === "running");
  return s.data.shared
    .map(({ name, rounds }) => ({ name, rounds: atOnce.filter((round) => rounds.includes(round.id)) }))
    .filter(({ rounds }) => rounds.length > 1 && rounds.some((round) => ids.has(round.id)));
}
