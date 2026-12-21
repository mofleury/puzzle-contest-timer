Status: done; depends on: 08_organizer_rework/12_date_fields_in_french; Setup is five sub-tabs, teams and participants a list beside an edit panel, every save undoable, numbers by the round's hundreds
Labels:

# 01: Setup pages

**Goal:** the organizer adds, edits and removes the contest, its rounds, participants and teams by hand, a page per
thing (`DESIGN.md`, The setup is a page per thing).

## Done when
- Setup's sub-tabs: Contest and rounds, Teams, Participants, Import and export (filled by 02), Badges (filled by 03).
- Teams and Participants: a list with search (and a round filter for teams) beside the selected item's panel; with
  nothing selected, the panel says what to do (S2).
- Participants added only in their tab, a name already taken warning; the team panel assigns existing participants by
  name, suggestions showing their other teams.
- A team saved with an explicit button and checked as a whole; contest and round fields saved as they are left; every
  save offers Undo; leaving a team with unsaved changes asks Save / Discard / Keep editing (`DESIGN.md`, The setup is
  a page per thing).
- What is locked once a round has started shows greyed with its reason (`docs/design.md`, Setup and its edits).
- New team numbers by the round's hundreds (`docs/design.md`, Contest model, Automatic numbers), in the team panel
  and the CSV import alike; date and time fields as `08_organizer_rework/12_date_fields_in_french` found.
- Today's Setup forms are removed.
- `./test.sh` passes, with chromedp tests of adding a participant, a team with members, an edit refused on a started
  round, Undo, and leaving an unsaved team; unit tests of automatic numbers (n01-n99, then 1n01-1n99, a taken number
  skipped).

## Approach
Built on the store of `08_organizer_rework/03_setup_storage`, whose edit rules refuse with a code the page words.
Today's automatic number is `smallestUnused` in `src/server/admin.go`, also used by `src/server/importcsv.go`: one
function taking the round's position replaces it for both.

## State
Done. The orchestrator settled the open choices before the build (homonyms refused with a live warning, a script on
the setup pages, one level of Undo in a fixed message, a new team's number prefilled, placeholders for Import and
export and Badges).

## Open questions
- The team panel when the participant is missing: a way to add them without leaving the team being edited, if the
  organizer finds the trip to the Participants tab too long once the pages are built. Ask after trying them.

## Outcome
Built:
- `src/contest/numbers.go`: `AutoNumber(position, used)` (n01-n99, then 1n01-1n99, then the smallest unused above),
  `Setup.RoundPosition`, `Setup.NextNumber(roundID)`, `Setup.NumberUsed`, `Setup.Clone`; `NewParticipantID` is now
  exported. Used by the team panel and by today's CSV import (`src/server/importcsv.go`); `smallestUnused` is gone.
  Unit tests in `src/contest/numbers_test.go`.
- `src/server/setuppages.go` (localhost only): the routes `GET /setup` (Contest and rounds), `/setup/teams`,
  `/setup/participants`, `/setup/import`, `/setup/badges`; `POST /setup/contest` (creates, then edits), `/setup/rounds`,
  `/setup/rounds/{id}`, `/setup/rounds/{id}/delete`, `/setup/participants`, `/setup/participants/{id}`,
  `/setup/participants/{id}/delete`, `/setup/teams`, `/setup/teams/{number}/delete`, `/setup/teams/import`,
  `/setup/undo`. Every edit goes through `h.saveSetup`, which keeps the setup before it for Undo (`setupUndo`, one
  level: refused with `undo_stale` once the setup changed since, and subject to the edit rules). A form comes back to
  the page it was sent from (`back` field); a refusal's placeholders travel as `e_<name>` in the query, so they do not
  clash with the page's own `number` and `round`. A refused team save renders the panel again (422) with the edits
  kept and marked unsaved.
- `src/web/templates/setup.html` (replaces `admin.html`), `src/web/static/setup.js`, styles at the end of
  `src/web/static/style.css`.
- Contest date: a text field `jj.mm.aaaa` / `dd.mm.yyyy` (`.`, `/`, `-` accepted, day first only), stored as
  `2026-12-20`, spelled out beside the field in the page's language (`setup.date_long`, weekday and month keys).
- Contest, round and participant fields save in the background as they are left; the toast at the bottom left offers
  Undo until the next action. A team saves with its button; leaving it changed (a list row, a tab, the header, the
  language) asks Save / Discard / Keep editing in a `<dialog>`; closing or reloading the tab gets the browser's own
  prompt.
- Locks once a round started: its pieces and time limit greyed with "only its name can change" and no delete; a
  team's number and round greyed, delete disabled, with the reason; a participant in a team cannot be deleted, the
  reason beside the button.
- Judge PIN, big screen links and QR codes, and "Open the big screen" stay on the Contest and rounds tab. The Import
  and export tab holds today's CSV import form (it adds teams); the Badges tab links to `/badges`.
- Live's "add this team" link for an unknown number is now `/setup/teams?team=new&number=N`, which opens a new-team
  panel with that number.
- Old routes `GET /setup` (old page), `POST /contest`, `/rounds`, `/teams`, `/teams/import` are gone.
- `docs/design.md` (Front-end stack) mentions the setup script; `DESIGN.md` says a taken name is refused.
- Tests: `src/server/setuppages_test.go` (HTTP: tabs, dates, round locks and deletion, participants, numbers, refused
  drafts, locked teams, Undo) and `src/server/setuppages_browser_test.go` (chromedp at 1024 px: adding a participant
  with the taken-name warning, a team with members picked by name and its Undo, an edit locked on a started round and
  fields saved as left, leaving an unsaved team: Keep editing, Discard, Save).

New strings (EN / FR):
- Tabs: "Contest and rounds" / "Concours et manches", "Teams ({count})" / "Équipes ({count})", "Participants
  ({count})" / "Participants ({count})", "Import and export" / "Import et export", "Badges" / "Badges"; tab bar label
  "Setup sections" / "Parties de la préparation".
- Contest and rounds: "Contest" / "Concours", "dd.mm.yyyy" / "jj.mm.aaaa", "{weekday} {day} {month} {year}" (both),
  weekdays and months (English capitalised, French lower case), "Rounds" / "Manches", "Teams: {count}" / "Équipes :
  {count}", "Locked: the round has started, only its name can change." / "Verrouillé : la manche a démarré, seul son
  nom change.", "Delete the round…" / "Supprimer la manche…", "Teams deleted with it: {count}. The participants
  stay." / "Équipes supprimées avec elle : {count}. Les participants restent.", "Delete the round and its teams
  ({count})" / "Supprimer la manche et ses équipes ({count})".
- Teams: "Teams" / "Équipes", "Search" / "Chercher", "Type a number or a name" / "Tapez un numéro ou un nom", "All
  rounds" / "Toutes les manches", "No." / "N°", "Team" / "Équipe", "Round" / "Manche", "No team matches. Change the
  search or the round, or add a team." / "Aucune équipe ne correspond. Changez la recherche ou la manche, ou ajoutez
  une équipe.", "No team yet. Add one, or import a CSV file." / "Aucune équipe pour l'instant. Ajoutez-en une, ou
  importez un fichier CSV.", "Add a round first, in the tab:" / "Ajoutez d'abord une manche, dans l'onglet :", "Pick a
  team in the list to edit it, or add one." / "Choisissez une équipe dans la liste pour la modifier, ou ajoutez-en
  une.", "New team" / "Nouvelle équipe", "Team {number}" / "Équipe {number}", "Number" / "Numéro", "The round's
  smallest free number is suggested." / "Le plus petit numéro libre de la manche est proposé.", "Locked: the round
  has started, the number and the round no longer change, and the team cannot be deleted." / "Verrouillé : la manche
  a démarré, le numéro et la manche ne changent plus, et l'équipe ne peut plus être supprimée.", "Team name
  (optional)" / "Nom d'équipe (facultatif)", "Otherwise, the participants' names" / "Sinon, les noms des
  participants", "Participants" / "Participants", "No participant yet." / "Aucun participant pour l'instant.", "Remove
  from the team" / "Retirer de l'équipe", "Add a participant" / "Ajouter un participant", "Type a participant's name"
  / "Tapez le nom d'un participant", "no team" / "aucune équipe", "No participant has this name. Add them first in the
  Participants tab." / "Aucun participant ne porte ce nom. Ajoutez-le d'abord dans l'onglet Participants.", "Save the
  team" / "Enregistrer l'équipe", "Don't save" / "Ne pas enregistrer", "Delete the team" / "Supprimer l'équipe".
- Unsaved team: "Team {number} has unsaved changes." / "L'équipe {number} a des modifications non enregistrées.",
  "The new team is not saved." / "La nouvelle équipe n'est pas enregistrée.", "Save" / "Enregistrer", "Discard" /
  "Abandonner", "Keep editing" / "Continuer la modification".
- Participants: "Participants", "New participant" / "Nouveau participant", "Type their first and last name" / "Tapez
  son prénom et son nom", "Add the participant" / "Ajouter le participant", "A participant already has this name. For
  another person, add something to the name, for example their town." / "Un participant porte déjà ce nom. Pour une
  autre personne, ajoutez quelque chose au nom, par exemple sa ville.", "Type a name" / "Tapez un nom", "Participant",
  "Teams" / "Équipes", "none" / "aucune", "No participant matches. Change the search, or add the participant." /
  "Aucun participant ne correspond. Changez la recherche, ou ajoutez le participant.", "No participant yet. Add one
  above, or import a CSV file." / "Aucun participant pour l'instant. Ajoutez-en un ci-dessus, ou importez un fichier
  CSV.", "Pick a participant to correct their name or see their teams, or add one. You then put them in a team from
  the Teams tab." / "Choisissez un participant pour corriger son nom ou voir ses équipes, ou ajoutez-en un. Il se met
  ensuite dans une équipe depuis l'onglet Équipes.", "Name" / "Nom", "In the teams" / "Dans les équipes", "No team." /
  "Aucune équipe.", "Delete the participant" / "Supprimer le participant", "Only possible when they are in no team." /
  "Possible seulement quand il n'est dans aucune équipe."
- Undo toast: "Undo" / "Annuler", "Change undone." / "Modification annulée.", "Contest saved." / "Concours
  enregistré.", "Contest created." / "Concours créé.", "Round {round} added." / "Manche {round} ajoutée.", "Round
  {round} saved." / "Manche {round} enregistrée.", "Round {round} deleted." / "Manche {round} supprimée.", "Team
  {number} added." / "Équipe {number} ajoutée.", "Team {number} saved." / "Équipe {number} enregistrée.", "Team
  {number} deleted." / "Équipe {number} supprimée.", "Participant added: {name}." / "Participant ajouté : {name}.",
  "Participant saved: {name}." / "Participant enregistré : {name}.", "Participant deleted: {name}." / "Participant
  supprimé : {name}.", "Teams imported: {count}." / "Équipes importées : {count}."
- Errors: "Nothing was undone: the setup has changed since." / "Rien n'a été annulé : la préparation a changé
  depuis.", "{name} is in a team: remove them from their teams first." / "{name} est dans une équipe : retirez-le
  d'abord de ses équipes.", "This participant no longer exists." / "Ce participant n'existe plus.", "This team no
  longer exists." / "Cette équipe n'existe plus."
- Changed: `error.contest_date` "Enter the date day first, for example 20.12.2026." / "Saisissez la date jour d'abord,
  par exemple 20.12.2026."; `error.team_names` "Add at least one participant to the team." / "Ajoutez au moins un
  participant à l'équipe."; `admin.import_help` now says the empty number gets the round's next automatic number and
  that the file adds teams.
- Removed (unused): `admin.team_names`, `admin.team_number`, `admin.add_team_button`, `admin.round_summary`,
  `admin.no_teams`, `error.contest_exists`.

For later tasks:
- 02 (CSV round trip) replaces the Import and export tab's body (`setup_import` in `setup.html`) and
  `importcsv.go`; numbers with `contest.AutoNumber` and the file's used numbers; save through `h.saveSetup` with a
  `setupNotice` to get Undo.
- 03 (badges) replaces `setup_badges` and adds "Print this badge" to `team_panel`.
- A setup page part that a background save changes needs `data-swap` and an `id` to be refreshed by `setup.js`.
- Known limit: a refused contest, round or
  participant field shows the message while the field keeps what was typed (not saved).
