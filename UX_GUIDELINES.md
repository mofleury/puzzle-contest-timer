# UX guidelines

What users expect from the interface. Follow these when adding or changing UI; the spec says *what* each screen does.

## Actions

- **Frequent actions take one tap.** No confirmation or extra field on an action done often.
- **Repeated actions must not fight the user.** No side effect that undoes what they just set up.
- **Touch-friendly**: large targets, nothing that needs hover or a right click to be reachable.
- **Controls sit next to what they act on.** A row of buttons does not mix scopes (one item, the whole page, a view).
- **Advanced tools stay folded until wanted**, so the common path stays simple.
- **The action taken under time pressure stays one tap and opens nothing**: the judge's Terminé records a tap, the
  number comes after.
- **What the thumb aims at never moves**: a keypad keeps its place whatever shows around it; a line above it has a
  fixed height and may give a short reason, full warnings go below.

## Saving and losing work

- **Nothing is lost silently, and nothing unwanted is saved silently.**
- **Settings act at once**: a switch or a choice applies as it is changed, with no OK or Cancel.
- A disabled button is better than an action that does nothing.

## Showing things

- **Labels say what they act on**: "Restore the previous note", not "Discard changes". Placeholders say what to do.
- **Verbs say what happens**: an action that computes something says so.
- **Text never pushes the layout**: a label showing messages of any length wraps instead of widening its container.
- **A panel never resizes to fit a text**: an empty-state or "no result" message goes in the content area (wrapped,
  with what to do next), never in a header or bar next to other controls; a long name is cut with "…" and shown in
  full on demand.
- **The main action of a scrolling panel stays in reach.**
- **Everything fits at the smallest supported screen, in French** (the longer language): buttons sharing a row wrap
  their text, long labels end with "…".
- **Same control, same look**, everywhere it appears.
- **Say what to do when there is nothing to show.**
- **Familiar controls over plain text.**
- **Dates and times are typed as text in one format** (day first, 24 h), never the browser's date or time widget: the
  widget follows the browser's language, not the page's (an English browser shows `mm/dd/yyyy` and AM/PM on a French
  page).

## How UI work is done

- Smallest useful version first; propose a short plan with defaults and let the user trim it.
- For wording, propose a few options and let the user pick.
- Reusable UI components are tested in isolation.
