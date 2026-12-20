# Coding conventions

Rules for new and touched code. Existing code is not refactored just to match them; fix it when you work on it.

## General

- A parameter or field of function type always holds a function the code can call as is: a caller with nothing to do
  passes a no-op, not `nil`. Why: the callee then calls it unconditionally, with no nil check.

## Comments

Do not use comments in general. A comment is kept only when the next reader needs something the code does not
contain: a reason that is not visible (a constraint, a library quirk, a rejected alternative) or an assumption the code
relies on without showing it.

- Name first: rename until no comment is needed, unit included (`clock_gap_ms`, not `gap` plus a comment).
- A comment gives reasons, not facts the code holds elsewhere (values, names, counts): they drift unnoticed. History,
  task numbers and why a change is correct go in the commit message.
- A file's header gives its role and what holds across it, extremely concise.
- Remove comments that do not fit when you see them, even in code you are not otherwise changing.

## Translations

- The UI is in English and French. No hardcoded UI strings: use translation keys (`judge.finish`), defined in the
  English and French files (keep both in sync). Named placeholders only.

## Data and files

- Every data change goes through one entry point; no code edits the state directly.
- Only the storage code touches files.

## Components

- A component (a Go package, a JavaScript module, a page part) runs and is tested alone, given only what it needs.
- Call down, signal up: the parent passes data down and listens to the component's events or callbacks; components
  never reach up or sideways.

## Tests

- Tests write to a temporary folder, never to real data or config.
- A test that logs an error fails.
