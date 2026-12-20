---
name: ux-review
description: Step back from incremental feature work and review the application's interface and user experience as a whole (task flows, where features live, visual hierarchy, consistency, feedback, the project's UX guidelines, layout robustness), then propose small, prioritized UI changes.
disable-model-invocation: true
---

# UX review

After a series of features added one at a time, each lands wherever there was room: the
interface drifts into crowded pages, scattered settings and inconsistent controls. This review
looks at the app as a whole, from each user's point of view, and proposes small fixes.
It changes no code until the user has picked what to do.

## 1. Read the intent first

- The spec in `docs/` and `GLOSSARY.md`: who uses each screen, on which device, and what each
  screen does.
- Planned work in `docs/tasks/` (the `task-tree` skill), so the review does not polish what is
  about to change and leaves room for what is coming.
- `UX_GUIDELINES.md`: the user's own rules; each one is a criterion (section 2.6).
- Ask about scope only if the user has not given it: whole app or one screen, what to leave out.

## 2. Criteria

1. **Task flows.** Walk through each user's core jobs end to end and count taps, detours and
   dead ends. Can a first-time user find the next step without being told?
2. **Information architecture.** Is each feature where one would look for it? Features on the
   wrong screen, near-duplicates, overloaded bars, settings scattered across places.
3. **Visual hierarchy and density.** The main content stands out from secondary controls; rare
   actions are not as prominent as frequent ones; spacing, alignment and grouping are consistent.
4. **Consistency.** Similar things look and behave alike: buttons vs. links, icons vs. text,
   wording and capitalization, disabled and selected states.
5. **Feedback and state.** The user always knows what is selected, what changed, whether work
   is saved or sent, why a button is disabled; warnings say what to do.
6. **Compliance with `UX_GUIDELINES.md`**, rule by rule.
7. **Layout robustness.** Small and large screens, French text (longer than English), long
   names, empty states.
   **Forced resizes:** a panel or bar must not change size because a text changed. Check each
   state change that swaps or sets text: the container's size stays the same and neighbouring
   controls do not jump.

## 3. Gather evidence

- **Read every UI template, script and stylesheet**: what screenshots cannot show (keyboard
  handling, hover-only hints, what is disabled when, messages shown).
- **Screenshots of every screen**, in English and French, at the smallest and largest supported
  sizes, with representative states (empty, typical, long texts, warnings shown). Drive a
  headless browser against the running app; write images to the scratchpad, and look at each one.
- Read the translation files for wording consistency: labels, capitalization, tone, terms used
  for the same concept (`GLOSSARY.md` gives the terms).

## 4. Report before changing anything

- Findings, each with: where (screen, file reference), the criterion it breaks, a severity
  (**blocks a task** / **slows it down** / **polish**), a screenshot when it helps, and a short
  suggested fix. Say which planned task it touches.
- Then group them into a few proposed changes, smallest and most valuable first, each one
  independently doable. For wording, offer a few options.
- Say what was and was not checked (screens not reached, states not shown).
- Wait for the user to trim and order the list.

## 5. Apply

Follow `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md`; one change at a time, smallest useful
version first, tests and a screenshot after each. Add any new rule the user states during the
review to `UX_GUIDELINES.md`. Commit only when asked.
