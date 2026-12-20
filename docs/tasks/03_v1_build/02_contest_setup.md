Status: todo; depends on: 03_v1_build/01_skeleton
Labels: ready-for-agent

# 02: Contest setup

**Goal:** the organizer sets up the contest on the admin page (contest, rounds, teams by CSV import or by hand), prints badges, starts each round and corrects a start.

## Done when
- The organizer creates the contest (name, date) and rounds (name, piece total, time limit) from admin forms.
- CSV import with columns number, names, round: numbers assigned when the column is empty; a number already used in
  the contest or an unknown round is refused with a message saying which line, and nothing from that file is added.
- A form adds one team; it works after its round has started (`team_added`).
- A badge page prints one large number per team (print stylesheet).
- **Start** on a round logs the round start with the laptop time; a start correction (new time, note) is logged as
  `round_start_corrected`, and the state's start is the latest correction.
- HTTP tests cover each form, the CSV import (assigned numbers, duplicate refused), the badge page and the start
  correction; all strings come from the EN/FR translation files.

## Approach
Read `CODING_CONVENTIONS.md` and `UX_GUIDELINES.md` first.

Design: [Contest model](../../design.md#contest-model), [Timing](../../design.md#timing) (round start). Plain forms: post, then redirect.

Editing or removing a team after it is added is not decided: leave it out unless it is trivial; if added, it is an
event of its own, never an edit.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
