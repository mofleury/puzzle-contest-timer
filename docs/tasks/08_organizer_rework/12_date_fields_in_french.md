Status: done; depends on: none; native date and time widgets follow the browser's language, not the page's: the setup uses text fields, day first, 24 h, the date echoed spelled out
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
Done. The alternative was chosen by the orchestrating session (option 2 below), recorded in
`08_organizer_rework/DECISIONS_TO_REVIEW.md` for the organizer to review.

## Open questions
-

## Outcome
Screenshots: [12_screenshots/](12_screenshots/). Names: `flag_*` = Chrome started with `--lang=<locale>` only (plus the
`Accept-Language` header); `env_*` = Chrome started with `LANG`, `LANGUAGE`, `LC_ALL` = `fr_CH.UTF-8` / `fr_FR.UTF-8`;
`setup_*` = the real Setup page (Create-contest form); `probe_*` = a throwaway page with `date`, `datetime-local` and
`time step=1` inputs.

**What exists today.** The Setup page has one date widget: the contest date (`type="date"`, `admin.html`). There is no
`datetime-local` field yet (a round starts with a button; start and finish corrections use `type="time" step="1"`). The
`datetime-local` and `time` rows below come from the throwaway probe page, to answer for the rebuilt forms.

**Mechanism.** In this headless-shell, `--lang` does NOT change the widgets nor `navigator.language`: both stay
`en-US` for `--lang=fr-CH` and `--lang=fr-FR`, whatever the `Accept-Language` header says. The page text on Setup does turn
French (the app reads the header), the widgets do not. Only the process environment (`LANG`/`LANGUAGE`/`LC_ALL`) changed
the display (`navigator.language` = `fr`).

| Case | Date | Round start (`datetime-local`) | Time (`time`) | Typed `20122026` (day first) | Typed `12202026` (month first) |
|---|---|---|---|---|---|
| `--lang=fr-CH` | `mm/dd/yyyy` ([setup](12_screenshots/flag_fr-CH_setup_empty.png), [probe](12_screenshots/flag_fr-CH_probe_empty.png)) | `mm/dd/yyyy, 12:00 AM`, 12 h | 12 h, AM/PM | refused: garbage value `22026-02-01` ([shot](12_screenshots/flag_fr-CH_probe_typed_day_first.png)) | accepted: `2026-12-20` ([shot](12_screenshots/flag_fr-CH_probe_typed_month_first.png)) |
| `--lang=fr-FR` | same as fr-CH ([setup](12_screenshots/flag_fr-FR_setup_empty.png), [probe](12_screenshots/flag_fr-FR_probe_empty.png)) | same | same | refused, same as fr-CH ([shot](12_screenshots/flag_fr-FR_probe_typed_day_first.png)) | accepted ([shot](12_screenshots/flag_fr-FR_probe_typed_month_first.png)) |
| env `fr_CH` | `dd/mm/yyyy` ([setup](12_screenshots/env_fr-CH_setup_empty.png), [probe](12_screenshots/env_fr-CH_probe_empty.png)) | `dd/mm/yyyy --:--`, 24 h | 24 h, no AM/PM | accepted: `2026-12-20` ([setup](12_screenshots/env_fr-CH_setup_typed_day_first.png), [probe](12_screenshots/env_fr-CH_probe_typed_day_first.png)) | read as 12 Feb: `2026-02-12` ([shot](12_screenshots/env_fr-CH_probe_typed_month_first.png)) |
| env `fr_FR` | identical to env `fr_CH` ([setup](12_screenshots/env_fr-FR_setup_empty.png), [filled](12_screenshots/env_fr-FR_probe_filled.png)) | identical | identical | accepted ([setup](12_screenshots/env_fr-FR_setup_typed_day_first.png)) | read as 12 Feb |

Findings:
- A widget is a segmented field: there is no free typing of `20.12.2026` or `20/12/2026`; the separators are fixed by the
  widget, and digits fill the segments in the widget's own order (day first only in a French-configured browser).
- The widget follows the browser's / OS's language, not the page language and not `Accept-Language`. A French page in
  an English-configured browser (as in the UX review) shows `mm/dd/yyyy` and 12 h AM/PM. A French organizer who types
  `20122026` there gets a wrong or empty value, and `12202026`-style input silently means something else in the other
  order: a real risk of a wrong contest date.
- In a French-configured browser it reads French: `dd/mm/yyyy`, 24 h. The segment placeholders stay the letters
  `dd/mm/yyyy` here, not `jj/mm/aaaa` (a real French Chrome probably shows `jj/mm/aaaa`; not verifiable here).
- fr-CH and fr-FR could not be told apart: the environment gave plain `fr` for both (no `fr_CH` locale is generated on
  this machine), so Swiss `20.12.2026` formatting was not seen.
- Year segment of `datetime-local`: typing 8 digits in a row runs the year over 4 digits (garbage `202614-12-20`);
  a person moves on with Tab or a separator, so those automated results are not a finding.

**Confidence.** Medium. The display mechanism (OS locale drives the widget, the page language does not) is standard
Chrome behaviour and matches the UX review. Headless-shell is not a full Chrome: it ignores `--lang`, shows `yyyy` for the
year, and I did not test the Android and iOS pickers (native sheets, different again).

**Options considered** (the fields do not read as French as they are):
1. Keep the native widgets and add the expected format next to them, e.g. a hint "20/12/2026, 14:30" in the page's
   language. Cheapest; the wrong-order risk stays for browsers not set to French.
2. Replace them with text fields with an explicit format (`jj.mm.aaaa`, `hh:mm`, `pattern` plus the server parsing the one
   format and echoing the parsed date back for confirmation). Reads the same in every browser and takes the typing the
   organizer expects; loses the native calendar picker and needs validation messages in both languages.
3. Separate numeric fields (day, month, year, hour, minute), a dropdown or number input each. Unambiguous on phones,
   heavier forms.
**Decided (orchestrator, to review): option 2.** Every date and time field the organizer types, in the setup pages and
in the in-round views alike, is a text field with one format whatever the browser: a date day first `jj.mm.aaaa`
(also accepting `/` and `-` as separators), a time 24 h `hh:mm` (`hh:mm:ss` where seconds matter: start and finish
corrections). The server parses that format and refuses anything else with a message in both languages; beside a date
field the date shows spelled out in the page's language ("samedi 20 décembre 2026") so a swapped day and month shows.
The placeholder shows the format in the page's language (`jj.mm.aaaa` / `dd.mm.yyyy`).
