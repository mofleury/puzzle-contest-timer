Status: done; depends on: 08_organizer_rework/04_setup_tooling/01_setup_pages; the Import and export tab exports the teams as CSV and imports the complete list through a preview and a confirmation
Labels:

# 02: CSV round trip

**Goal:** export the setup, edit it in a spreadsheet, import it again, seeing what changes before anything is saved.

## Done when
- Export gives the full list of teams, one row per participant (`docs/design.md`, Setup and its edits); with no data
  yet, a blank CSV with only the headers, as a template.
- Import shows a preview of what changes (teams and participants added, changed, removed; rows refused and why) and
  saves only once confirmed; rows breaking the edit rules on started rounds are refused in the preview.
- An export imported unchanged changes nothing.
- Today's CSV import is replaced.
- `./test.sh` passes, with a chromedp test of import, preview and confirm.

## Approach
In the Import and export tab of 01. The import builds the next whole `Setup` and saves it through
`contest.Store.ChangeSetup`, which checks every rule; its refusals carry no CSV line number, so the preview needs its
own per-line checks first (`08_organizer_rework/03_setup_storage`, Outcome).

## State
Done. The orchestrator settled the open choices before the build (see Outcome).

## Open questions
-

## Outcome
Built:
- `src/contest/csvimport.go`: `PlanImport(setup, state, rows)` checks the rows line by line and returns the next
  `Setup` with the teams added, changed and removed, the participants created and the refused lines (`Refusal` with
  a `line` argument); `Setup.ExportRows`. Unit tests in `csvimport_test.go` (an export imported unchanged is an
  empty plan, every refusal, started rounds). `ChangeSetup` stays the final judge.
- `src/server/importcsv.go`: `GET /setup/export.csv` (`teams.csv`, `;`, UTF-8 BOM, CRLF, header
  `number;round;team name;participant`), `POST /setup/import` (preview, saves nothing, carries the file in a hidden
  field), `POST /setup/import/confirm` (plans again against the setup as it then is, saves through `h.saveSetup`, so
  Undo works). Today's import (`/setup/teams/import`, columns `names`) is gone. The import reads `,` or `;`, a BOM,
  and the four titles in any order, case-insensitive, English whatever the UI language.
- Rules settled: teams are identified by number, participants by name (`SameName`); rounds by name; a team absent
  from the file is removed (refused on a started round); participants left in no team stay; a team is changed by its
  round, team name or set of participants; rows of one number disagreeing on round or team name are refused; a file
  with no row is refused; automatic numbers avoid every current number and the file's.
- Template `setup_import` and `import_preview` in `setup.html`: Export, Import, then the preview with lists of
  added, changed (before and after), removed teams and created participants, a Confirm button, or the refused lines
  in a Line / Problem table with no Confirm button, or "No change".
- Tests: `admin_test.go` (preview, confirm, refusals, export, unchanged export), `setuppages_browser_test.go`
  (chromedp: upload, refused preview, preview, confirm, Undo).

Strings (EN / FR), as approved: "Export" / "Export"; "Download the teams (CSV)" / "Télécharger les équipes (CSV)";
"With no team yet, the file holds only the column titles: a template to fill in." / "Sans équipe, le fichier ne
contient que les titres des colonnes : un modèle à remplir."; "Import"; "Choose a CSV file" / "Choisir un fichier
CSV"; "Preview the import" / "Voir l'aperçu de l'import"; the help "The file is the complete list of teams, one row
per participant: number, round, team name, participant. Teams missing from the file are removed. Nothing is saved
before you confirm." / "Le fichier est la liste complète des équipes, une ligne par participant : numéro, manche,
nom d'équipe, participant. Les équipes absentes du fichier sont supprimées. Rien n'est enregistré avant votre
confirmation."; "Preview of the import" / "Aperçu de l'import"; "Teams added: {count}" / "Équipes ajoutées : {count}";
"Teams changed: {count}" / "Équipes modifiées : {count}"; "Teams removed: {count}" / "Équipes supprimées : {count}";
"Participants created: {count}" / "Participants créés : {count}"; "No change: the file matches the setup." / "Aucun
changement : le fichier correspond à la préparation."; "Confirm the import" / "Confirmer l'import"; "Cancel" /
"Annuler"; "Nothing is imported. Fix these lines in the file, then choose it again." / "Rien n'est importé.
Corrigez ces lignes dans le fichier, puis choisissez-le à nouveau."; "Line" / "Ligne"; "Problem" / "Problème";
toast "Import done: {added} added, {changed} changed, {removed} removed." / "Import effectué : {added} ajoutées,
{changed} modifiées, {removed} supprimées."; the line errors `error.csv_*` as proposed to the orchestrator (unknown
round, bad number, missing participant, rows disagreeing, participant in two teams or twice in one, started round's
team removed or moved, unreadable file, wrong titles, no row).
- Removed (unused): `admin.import_title`, `admin.import_help`, `admin.import_file`, `admin.import_button`,
  `error.csv_missing_names`, `error.csv_duplicate_number`.
- Small deviations: the "team {number}" of a team listed twice shows the team name for a team with no number; the
  Line column repeats the line already named in the message.
