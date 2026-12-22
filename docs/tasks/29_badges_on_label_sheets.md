Status: done; depends on: none; badges print on five label sheet formats or plain A4, not yet tried on real label paper
Labels:

# 29: Badges on label sheets

**Goal:** the organizer prints the badges on pre-cut A4 label sheets (Avery Zweckform and the like), or on plain
paper with cutting lines.

## Done when
- The Badges tab offers the paper: plain A4 (the default) or one of the sheets 3652, 3474, 3669, 4781, L4784 to L4787.
  The preview shows the printed pages, and each badge prints inside its label.
- Cutting lines are a choice whatever the paper: on by default on plain paper, off on label sheets. With a label
  sheet chosen, they let an organizer without pre-cut paper print that size on plain paper and cut it.
- A partly used label sheet can be used up: printing starts at the label given, for all the badges or for one team's.
- The number dominates; a long name takes two lines, then ends with "…", never reaching the next label.
- With a label sheet, the page says to print at 100% and to test on plain paper first.
- The paper and the cutting lines are remembered on the laptop; the first label is not, as it changes at each print.
- A browser test prints to PDF and checks the page count, and the positions are checked on the page.

## Approach
- A sheet is data: label size, columns, rows, gaps. The grid is centred on the page, as on all of these sheets.
- Text stays 4 to 5 mm inside the label: many printers cannot print the edge of the page, and paper shifts.
- Left out until a test print shows the need: custom dimensions, a printer offset.

## State
Done.

## Open questions
Left for the first print on real label sheets, on plain paper first, held against the sheet:
- The 3652's layout is computed from its label size, not taken from a template.
- Can judges read the number (about 2 cm type on a 3652) at working distance?

## Outcome
- The formats are one line each in `src/server/badgesheets.go`; `src/web/static/badges.js` lays the badges out, on the
  Badges tab and for one team's badge. Tests: `badgesheets_test.go`, `badges_browser_test.go`.
- The team's name prints bold, the round's in italic.
- Printing differs between browsers: Firefox resolves container query units against the page, so the sizes are lengths;
  a part of the page left visible and wider than A4 makes the browser shrink every badge. The tests run in Chrome only:
  after a layout change, export a PDF from Firefox too.
