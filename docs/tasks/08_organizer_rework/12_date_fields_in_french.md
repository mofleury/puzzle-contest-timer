Status: todo; depends on: none
Labels:

# 12: Date fields in a French browser

**Goal:** know how the setup's date and time fields show in a French browser, before
`08_organizer_rework/04_setup_tooling` builds its forms.

## Done when
- The contest date and the round start fields are checked in Chrome with a French locale (`--lang=fr-CH` and
  `fr-FR`): what they show and accept, with screenshots linked from **Outcome**.
- If they do not read as French (the UX review saw en-US formats), **Outcome** says what the setup pages do instead.

## Approach
Done by an agent alone, no decision to take: headless Chrome through chromedp, or the `run` skill, on today's Setup
page. The fields are browser widgets (`type="date"`, `type="datetime-local"`), so the result holds for the rebuilt
pages too.

## State
Not started.

## Open questions
-

## Outcome
(filled when done)
