Status: done; depends on: none; the button that replaces the focused one takes the focus
Labels:

# 33: The keyboard focus survives a refresh of the to-do list

**Goal:** a button of the to-do list keeps the keyboard focus when the list is fetched again.

## Done when
- After an Undo, the focus stays on the line's button through the next refresh; so does the focus on any closed line's
  button and on a filter.
- A browser test shows each; `./test.sh` passes.

## Approach
- A closed line and the filter bar are replaced by the elements just fetched (`web/static/rounds.js`), and the focus
  drops to the page. It was so before task 30, which found it.

## State
Done.

## Open questions

## Outcome
`render` in `web/static/rounds.js` gives the focus to the same button of the element just fetched, without scrolling.
Test: `TestTheFocusStaysOnItsButtonThroughRefreshesOfTheToDoList`.
