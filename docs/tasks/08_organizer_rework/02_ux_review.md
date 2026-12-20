Status: done; depends on: none; Live mixes every job of the day: the in-round views get a redesign by job (round view, judges and devices, log), prototyped first
Labels:

# 02: UX review of the organizer views

**Goal:** a list of what makes the organizer views inconvenient today, each finding sorted into a fix task.

## Done when
- Every organizer page is reviewed against `UX_GUIDELINES.md` by walking through a contest day with a running app:
  Setup, badges, Live (flags, ranking, activity, judges, add by hand, export), the history and log views, and tunnel
  setup.
- The findings are written in this task's **Outcome**, each with the page, what is wrong and why it matters, and
  sorted:
  - setup pages: these feed `08_organizer_rework/04_setup_tooling`, since that part gets rebuilt; not fixed as they
    are;
  - in-round pages: these go into `08_organizer_rework/05_in_round_redesign`.
- The organizer has read the findings and added their own.

## Approach
Run the app (`run` skill or `./build.sh`), set up a contest with a few rounds and teams, start a round and send
finishes, flags and counts from a judge page, and take screenshots along the way.

## State
Done.

## Open questions
-

## Outcome
Reviewed on 2026-12-20 on a running app: a contest of 3 rounds (one with a long name) and 8 teams (long names), 3
judges (one long name), two rounds running in parallel, finishes, counts, a cancel and each kind of flag sent through
the judge API; screenshots at 1024 and 1600 px, in French and English. Not checked: the tunnel up and its QR code,
printing, a browser in French locale (date and time fields showed en-US formats), widths below 1024 px, rounds of 100+
teams, the exported file's contents.

### The main finding, settled with the organizer
Live puts every job of the day on one page: settling flags (often, under pressure, per round), watching the ranking,
starting and correcting rounds (rare, cannot be undone), exporting (once per round), adding by hand (rare), the
activity feed (investigation), judges and their QR codes, the tunnel (on arrival, then when something is wrong). The
round is the unit of work, but its flags, ranking, start and export sit in four different sections of a 4000 px
page. Live also lacks what the end of a round needs: a clock per round, and the teams with neither a finish nor a
count once the time limit is reached.

The organizer's answers (2026-12-20):
- Rounds can run in parallel.
- The big screen is probably enough for the ranking: the organizer does not need to watch it closely.
- A page for judges and devices is right: it is a separate activity.
- The activity feed is for investigating (a team's result that looks wrong, a judge unsure of what they did), not for
  watching during a round.
- This goes beyond fixes: `08_organizer_rework/05_in_round_redesign` redesigns the in-round views, prototype first.
  The direction is in `DESIGN.md` (In-round views by job).

### In-round findings (for `08_organizer_rework/05_in_round_redesign`)
Severity: **S** slows a task down, **P** polish. Each is checked against the redesign: fixed by it, or fixed in it.
- L1 **S**, Live forms (`server/admin.go` redirectTo): a refused form reloads at the top with what was typed lost and
  its `<details>` closed; the error shows at the top, far from the form. A decision that succeeds gives no feedback
  either. Breaks "nothing is lost silently".
- L2 **S**, Live layout: one 60rem column, ~4000 px long even at 1600 px; flags and ranking never in view together;
  judges' QR codes and add by hand at the very bottom.
- L3 **P**, header: three rows at 1024 px; the open-flags counter switches from plain text to a framed link, so the
  header reflows ("a panel never resizes to fit a text"); "Set up the tunnel" twice.
- L4 **S**, navigation: each page has its own set (Setup has no Log, Log and history pages have no Setup, Badges "Back
  to the admin page" goes to Live though opened from Setup); actions (open the big screen, print badges) mixed with
  page links.
- L5 **S**, "Start the round": one tap, no confirmation, no undo (a correction only moves the time); a rare,
  irreversible action that looks like any button.
- L6 **P**, judges' "Sign out": a large button on every row, no confirmation; a misclick mid-round makes the judge sign
  in again.
- L7 **P**, ranking rows: two text links per row ("History of this item / of this team") wrap and double the row
  height; "Flagged" is plain text, not a way to the flag.
- L8 **S**, flag Decide forms: one note field shared by all buttons; destructive and corrective buttons look alike;
  buttons acting on the other item ("Discard the earlier finish") share the row (mixed scopes); "Add this team" leaves
  for Setup; "Add your own count" reloads to the form at the bottom of the page.
- L9 **P**, `static/refresh.js`: while one Decide is open, the whole flag list stops refreshing, while the header
  counter goes on: the two disagree.
- L10 **P**, recent activity: running prose, hard to scan (judge name with no label, times and flags inline); Restore
  only there.
- L11 **P**, add a finish by hand: the time is empty, though it is usually "now".
- L12 **S**, Log (`templates/history.html`): oldest first on a long page; rows ~100 px tall because the history link
  breaks over three lines, plus a Raw JSON fold per row; filters apply only on "Filter"; titles "Journal" and
  "Journal complet", and item and team history pages also titled "Journal".
- L13 **P**, team history: one table per item, columns not lined up between them.
- L14 **S**, wording: "Arrivée des juges" (judges join) reads as "the judges' finish"; "Heure du portable" (laptop
  time) reads as the phone's time in Swiss French; "écran géant" in the log, "grand écran" elsewhere; "Code PIN" vs
  "PIN"; "élément" / "item" is not a glossary term; dates in ISO ("le 2027-03-14").
- L15 **P**, tunnel setup: "No authtoken saved yet" sits between the two fields in the form's row; the address
  placeholder is cut ("https://your-name.ngrok-").

### Setup findings (for `08_organizer_rework/04_setup_tooling`, not fixed as they are)
- S1 **S**: what the day itself needs is split: the judge PIN on Setup, the judges' QR codes on Live, the big screen on
  another device on Setup between the CSV import and the rounds. The judges and devices page of the redesign takes
  them.
- S2 **S**: four forms (round, team, CSV import, big screen) above the list, which comes last; the team form wraps its
  number field to a second line; nothing can be edited or removed.
- S3 **S**, badges: no print button (Ctrl+P only); the round is not shown though `badge.Round` is computed; the back
  link is wrong.
- S4 **P**: "New PIN" acts in one tap and changes the QR codes judges scan.

### Found on the way (bugs, not UX)
- `static/style.css`: the `.log-table pre` rule has no closing brace, so `.ok` and `.tunnel-state` nest under it; the
  tunnel's "up" style probably never applies.
- A finish tapped before its round's start shows 0:00:00, ranked first, with no flag (seen on Duos, team 6).
