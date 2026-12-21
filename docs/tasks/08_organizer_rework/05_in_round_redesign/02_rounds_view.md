Status: done; depends on: 08_organizer_rework/05_in_round_redesign/01_shared_frame, 08_organizer_rework/09_to_do_list_behaviour, 08_organizer_rework/10_judge_page_and_to_do_wording, 08_organizer_rework/12_date_fields_in_french; the page at / is round cards above one to-do list, decided in place with Undo; Live trimmed to /live
Labels:

# 02: Rounds view

**Goal:** the main view of the contest day: round cards above one to-do list for all rounds (`DESIGN.md`, The rounds
view is one to-do list).

## Done when
- Round cards: name, clock and stage, open to-do count; Start with a confirmation that says it cannot be undone (L5);
  Ranking after the start, in a side panel with Export, a flag mark on a row leading to its to-do line, history
  reached from the team's number, not links on every row (L7).
- The to-do list: every round's flags, the unknown numbers, and once a round's time limit is reached its teams with
  no result grouped in one line per round that unfolds; in the order of `DESIGN.md` (The rounds view is one to-do
  list): unknown numbers, then each round's flags oldest first, then its teams with no result; filter by round.
- Each line decides in place in its own panel with its own note; actions on the other item of a flag set apart;
  destructive actions look destructive (L8); add a count or a finish from a line or a team, the time preset to now
  (L11), without leaving the view; time fields as text, 24 h, as `08_organizer_rework/12_date_fields_in_french`
  decided (not `type="time"`, which shows AM/PM in an English browser).
- A decision that succeeds greys its line in place, saying what was decided, with Undo on the line, until the next
  refresh; one refused keeps what was typed and shows the error next to it (L1).
- The live refresh updates the list while a decision panel is open, keeping that line and what is typed in it (L9).
- Checked with 60+ teams in a round and 40 of them with neither a finish nor a count: the list stays workable, the
  flags still in view. Two running rounds workable at once (L2).
- The words of `08_organizer_rework/10_judge_page_and_to_do_wording`.
- `./test.sh` passes, with chromedp tests of start, deciding a flag, Undo, and adding a count.

## Approach
Replaces Live's flags, ranking, start, export and add by hand. Split again if large (cards and ranking, then the to-do
list).

## State
Done, in one pass. The orchestrator settled the open choices (2026-12-20): a decided line stays until the page is
reloaded; a grouped line counts 1; Undo of an acceptance is a new event; Live trimmed to `/live`; start correction in
the ranking panel; "Add this team" links to Setup; the wordings proposed for what the files left open.

## Open questions
-

## Outcome
Built:
- `src/server/rounds.go`: the rounds view at `GET /` (`roundsPage`), fragments `GET /rounds/cards`, `/rounds/todo`,
  `/rounds/ranking/{id}`. `newToDoView` builds the list in the order of `DESIGN.md`; `teamsWithNoResult` (a round past
  its time limit: teams with neither a counting finish nor count nor an open flag); `roundsToDo` counts lines per
  round, a grouped line as 1; `openToDo(state, now)` (the header's count) sums them. `numberLogURL` gives
  `/log?round=<id>&number=<n>&back=/` (no `round` for an unknown number).
- `src/server/organizer.go`: decisions (`POST /items/{id}/{action}`, new action `unaccept`), `POST /add/finish`,
  `/add/count` and `POST /rounds/{id}/start-correction` answer a fetch (`Accept: application/json`) with
  `{"done": "<what was decided>", "undo": {"url", "fields"}}`, or 422 `{"error": "<message>"}`; a plain form post
  still redirects (to `/`, or `/live` for `back=/live`). Undo: restore for a discard, `unaccept` for an acceptance,
  a correction back to the previous number, or to the exact previous time (field `at`, RFC 3339), discard for an
  added item. Live is now `GET /live` (header view: Judges and devices) with only the judges section (tunnel line,
  big screen link, judges table, QR codes) and the recent activity; its flags, ranking, start, start correction and
  add by hand are gone. Judge sign-out redirects to `/live`.
- `src/contest/decisions.go`: event `item_acceptance_withdrawn` (`ItemAcceptanceWithdrawn`), in `docs/design.md`
  (Events), the item history and the log's kinds.
- `src/web/templates/rounds.html`, `src/web/static/rounds.js` (clocks ticking, start dialog, to-do refresh every 2 s
  merged in place keeping open and decided lines with their typing and focus, filters, decisions by fetch, Undo,
  `#todo-<itemID>` opens and shows a line), `style.css` (rounds view, ranking side panel by `:target`).
- Header: Judges and devices → `/live#judges`, clocks → `/live#judge-<id>` / `/live#judges`, to-do → `/#todo`.
- Tests: `src/server/rounds_test.go` (JSON answers and each Undo, refusals, order and counts, nothing to count
  before the limit), `organizer_browser_test.go` (start only after the confirmation, decide and Undo, decided line
  kept through refreshes and gone after a reload, refused decision keeps typing, refresh with an open panel keeps
  typing and focus, add a count from the teams still to count, 65 teams with 40 to count plus two running rounds at
  1024 px in French, ranking panel and flag mark), `organizer_test.go`, `header_test.go` updated; contest test for
  the new event.

Findings: L1 (in-place decisions, refusals beside the form), L2 (cards and one list; the ranking in a side panel), L5
(confirmation dialog), L7 (no history links on rows: the number leads to the log; the flag mark leads to its line),
L8 (a panel and note per line; destructive actions red; the other item apart; add your own count in place), L9, L11
fixed. L8's "Add this team" still leaves for Setup (`/setup/teams?team=new&number=N`, a new tab), not fixed: a team's
participants are assigned in Setup's team panel (`DESIGN.md`, The setup is a page per thing). L14 in this view:
"comptage" instead of "décompte" in the flag and add-by-hand texts, no "élément" on Restore.

New strings (FR / EN), keys `rounds.*`, `todo.*`: the stage lines "Pas démarrée · {teams} équipes · {limit} min",
"Reste {remaining} · démarrée à {time}", "Temps limite atteint · démarrée à {time}"; "{count} à faire"; "Démarrer la
manche…"; "Classement"; the dialog "Démarrer « {round} » ?", "{teams} équipes, {limit} min. L'horloge part maintenant
pour toutes les équipes et le grand écran. Un départ ne peut pas être annulé, seulement corrigé.", "Ne pas démarrer",
"Démarrer maintenant"; "Classement : {round}"; "Alerte ouverte : voir sa ligne à faire"; "À faire"; "Tout ({count})",
"{round} ({count})", "Sans manche"; "Rien à régler pour l'instant. Les alertes et les équipes sans résultat
apparaîtront ici."; "Décider…", "Fermer", "Annuler"; "Pourquoi, pour le journal"; "hh:mm:ss"; "L'arrivée plus tôt :
{time}, juge {judge}", "L'arrivée de l'équipe : …", "L'autre comptage : {count}, juge {judge}", "Écarter l'autre
comptage"; "À compter", "{round} : {count} équipes encore à compter", "Voir les équipes", "Ajouter un comptage",
"Ajouter une arrivée"; decided: "Acceptée" / "Accepté", "Arrivée écartée", "Comptage écarté", "Arrivée plus tôt
écartée", "Numéro corrigé : {number}", "Heure corrigée : {time}", "Comptage ajouté", "Arrivée ajoutée". English as
proposed to the orchestrator. Added on the way, not in the approved list: "{round} : 1 équipe encore à compter" /
"{round}: 1 team still to count"; "Pas enregistré : l'ordinateur n'a pas répondu. Réessayez." / "Not saved: the laptop
did not answer. Try again." (a fetch with no answer); "Rétablir cette arrivée" / "ce comptage" (Restore on Live);
log kind "Acceptation retirée" / "Acceptance withdrawn" and history "acceptation retirée".
Removed keys: `live.flags`, `live.ranking`, `live.no_flags`, `live.unknown_numbers`, `live.decide`, `live.flagged`,
`live.team_history`, `live.restore`, `add.title`, `add.finish`, `add.count`, `add.number`, `admin.start`.

For later tasks:
- 03 (judges and devices) replaces `/live`: move the judges section, then change `headerViews` and the clock targets in
  `header.go`; the activity feed and its Restore (`back=/live`) go to the log (04).
- 06 (retire Live): what is left of Live is `organizer.html`, `livePage`, `livePart` and the views in
  `organizer_views.go` (activity, judges; the export stays).
- The card's clock shows elapsed time also after the time limit (as the prototype).
- `rounds.start_text` says "1 teams" for a single team (no singular key).
