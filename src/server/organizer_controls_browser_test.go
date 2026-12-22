package server_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// The controls the organizer's pages share, at the smallest supported screen, in French.

func controlsContest(t *testing.T, deps server.Deps) {
	t.Helper()
	start := liveContest(t, deps)
	setName(t, deps.Contests.Current(), "Championnat romand de puzzle par équipes")
	record(t, deps, contest.JudgePinSet{Pin: "123456"}, contest.JudgeSignedIn{JudgeID: "j1", Name: "Jade", TokenHash: "h1"})
	for i := range 12 {
		record(t, deps, contest.FinishRecorded{FinishID: fmt.Sprint("unknown", i), Number: 900 + i, TapTime: start.Add(time.Duration(i) * time.Minute), Judge: "j1"})
	}
}

func (l laptop) open(url, ready string) {
	l.t.Helper()
	l.do(chromedp.Navigate(url), chromedp.WaitVisible(ready))
}

type statusSlots struct {
	Sizes []string
	Cut   []string
	ToDo  string
	Name  float64
}

const measureStatusSlots = `(() => {
	const slots = [...document.querySelectorAll(".status-slot")];
	const size = (e) => { const r = e.getBoundingClientRect(); return r.width + "x" + r.height; };
	return {
		sizes: slots.map(size),
		cut: slots.filter((e) => e.scrollWidth > e.clientWidth).map((e) => e.textContent),
		toDo: slots[0].textContent,
		name: document.querySelector(".app-contest").getBoundingClientRect().width,
	};
})()`

func TestTheStatusSlotsHoldATwoDigitToDoCountAndTheLongestTunnelTextAtOneSize(t *testing.T) {
	calmDeps := newDeps(t)
	setupContest(t, calmDeps)
	l := openLaptop(t, calmDeps, "/?lang=fr", ".app-header")
	calm := eval[statusSlots](l.browserPage, measureStatusSlots)

	deps := newDeps(t)
	controlsContest(t, deps)
	deps.Tunnel.Runner.Start(newFake(t, tunnel.State{Status: tunnel.Reconnecting}))
	l = openLaptop(t, deps, "/?lang=fr", ".app-header")
	busy := eval[statusSlots](l.browserPage, measureStatusSlots)

	if busy.ToDo != "À faire : 13" {
		t.Errorf("to do %q, want two digits", busy.ToDo)
	}
	if len(calm.Cut)+len(busy.Cut) > 0 {
		t.Errorf("cut texts: %q, %q", calm.Cut, busy.Cut)
	}
	if !slices.Equal(calm.Sizes, busy.Sizes) {
		t.Errorf("the slots went from %v to %v", calm.Sizes, busy.Sizes)
	}
	if busy.Name < 120 {
		t.Errorf("the contest name has %.0f px", busy.Name)
	}
}

func TestTheTilesShowTheirStatesColour(t *testing.T) {
	const grey, green, orange, red = "rgb(156, 163, 175)", "rgb(21, 128, 61)", "rgb(217, 119, 6)", "rgb(185, 28, 28)"
	const border = `(id) => { const s = getComputedStyle(document.getElementById(id)); return s.borderTopWidth + " " + s.borderTopColor; }`
	deps := newDeps(t)
	judgeLiveContest(t, deps)
	l := openLaptop(t, deps, "/judges?lang=fr", "#judges-tiles")
	check := func(tile, state, colour string) {
		t.Helper()
		if got := eval[string](l.browserPage, `(`+border+`)("`+tile+`")`); got != "6px "+colour {
			t.Errorf("%s, %s: top border %s, want 6px %s", tile, state, got, colour)
		}
	}
	check("tunnel", "unused", grey)
	check("screen", "not showing", grey)
	local := red
	if eval[bool](l.browserPage, `document.querySelector("#local-network .addresses") !== null`) {
		local = green
	}
	check("local-network", "as this machine is", local)

	fake := newFake(t, tunnel.State{Status: tunnel.Up})
	deps.Tunnel.Runner.Start(fake)
	for _, tc := range []struct {
		status tunnel.Status
		colour string
	}{{tunnel.Up, green}, {tunnel.Reconnecting, orange}, {tunnel.Off, red}} {
		fake.SetState(tunnel.State{Status: tc.status})
		l.do(chromedp.Reload(), chromedp.WaitVisible("#tunnel"))
		check("tunnel", string(tc.status), tc.colour)
	}
}

const contestButtonLook = `(() => {
	const button = document.querySelector(".contest-button");
	const s = getComputedStyle(button);
	const arrow = button.lastElementChild.getBoundingClientRect();
	const holder = document.querySelector(".app-contest").getBoundingClientRect();
	const shown = arrow.width > 0 && arrow.left >= holder.left && arrow.right <= holder.right;
	return [button.getBoundingClientRect().height, s.padding, s.border, s.borderRadius, s.backgroundColor, s.color, s.fontWeight, shown ? "▾ shown" : "▾ cut"].join(" | ");
})()`

// sharedLooks lists, for each visible button with no look of its own, "kind | look", then what is wrong with its text's
// place. A button whose text wraps is taller on purpose, so only the height of those with one line counts.
const sharedLooks = `(() => {
	const own = ".contest-button, .contest-pick, .card-todo, .link-button, .route-button, .chip-remove, .suggestions button, .todo-filters button";
	const looks = new Set();
	for (const e of document.querySelectorAll("button, a.button")) {
		if (e.matches(own) || !e.checkVisibility({ visibilityProperty: true })) continue;
		const s = getComputedStyle(e);
		const box = e.getBoundingClientRect();
		const range = document.createRange();
		range.selectNodeContents(e);
		const text = range.getBoundingClientRect();
		const kind = ["primary", "danger"].find((k) => e.classList.contains(k)) ?? "plain";
		const oneLine = text.height < 1.8 * parseFloat(s.fontSize);
		const off = Math.max(Math.abs(text.top + text.bottom - box.top - box.bottom), Math.abs(text.left + text.right - box.left - box.right)) / 2;
		looks.add([kind, oneLine ? box.height : 44, s.padding, s.border, s.borderRadius, s.backgroundColor, s.color, off <= 1 ? "centred" : "text off by " + off + ": " + e.textContent.trim()].join(" | "));
	}
	return [...looks];
})()`

const unfold = `for (const d of document.querySelectorAll("details")) d.open = true;
	for (const e of document.querySelectorAll(".todo-panel, .todo-teams")) e.hidden = false;`

const openEveryDialog = `for (const d of document.querySelectorAll("dialog")) if (!d.open) d.showModal();`

func TestButtonsHaveOneLookOnEveryOrganizerPageAndInDialogs(t *testing.T) {
	want := []string{
		"danger | 44 | 8px 14.4px | 1px solid rgb(185, 28, 28) | 6px | rgb(255, 255, 255) | rgb(185, 28, 28) | centred",
		"plain | 44 | 8px 14.4px | 1px solid rgb(136, 136, 136) | 6px | rgb(255, 255, 255) | rgb(17, 17, 17) | centred",
		"primary | 44 | 8px 14.4px | 1px solid rgb(29, 78, 216) | 6px | rgb(29, 78, 216) | rgb(255, 255, 255) | centred",
	}
	const wantContestButton = "44 | 0px 8px | 1px solid rgba(0, 0, 0, 0) | 6px | rgba(0, 0, 0, 0) | rgb(255, 255, 255) | 600 | ▾ shown"
	deps := newDeps(t)
	controlsContest(t, deps)
	namedContest(t, deps, "Entraînement")
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	l := laptop{openPage(t, 1024, 768)}
	seen := map[string]bool{}
	check := func(where string) {
		t.Helper()
		for _, look := range eval[[]string](l.browserPage, sharedLooks) {
			seen[look] = true
			if !slices.Contains(want, look) {
				t.Errorf("%s: %s", where, look)
			}
		}
	}

	for _, path := range []string{"/?lang=fr", "/judges?lang=fr", "/log?lang=fr&round=r1&number=1", "/setup?lang=fr", "/setup/teams?lang=fr&team=1", "/setup/participants?lang=fr", "/setup/import?lang=fr", "/setup/badges?lang=fr"} {
		l.open(base+path, ".app-header")
		if got := eval[string](l.browserPage, contestButtonLook); got != wantContestButton {
			t.Errorf("%s: contest button %s, want %s", path, got, wantContestButton)
		}
		l.run(unfold)
		check(path)
		l.run(openEveryDialog)
		check(path + ", dialogs")
	}

	l.open(base+"/?lang=fr#ranking-r1", "#ranking-r1 a.button")
	check("ranking panel")

	record(t, deps, contest.RoundStarted{RoundID: "r2"})
	l.open(base+"/judges?lang=fr", ".app-header")
	l.click(".contest-button")
	l.waitFor(`document.querySelector(".contest-menu .contest-new-form") !== null`)
	l.click(".contest-delete-ask")
	check("contest menu")
	l.click(".contest-open-form button")
	l.waitFor(`document.querySelector("dialog.contest-dialog[open]") !== null`)
	check("contest dialog")

	for _, look := range want {
		if !seen[look] {
			t.Errorf("no button seen with the look %s", look)
		}
	}
}

// covered lists what hides any part of the element: the window's edges, or another element over one of its corners.
const covered = `(e) => {
	const r = e.getBoundingClientRect();
	const at = (x, y) => { const over = document.elementFromPoint(x, y); return over && (e.contains(over) || over.contains(e)) ? "" : (over ? over.tagName + "." + over.className : "the window's edge"); };
	const middle = (r.left + r.right) / 2;
	return [...new Set([at(middle, r.top + 2), at(middle, r.bottom - 2)])].filter(Boolean).join(", ");
}`

func (l laptop) coveredBy(selector string) string {
	l.t.Helper()
	return eval[string](l.browserPage, fmt.Sprintf(`(%s)(document.querySelector(%q))`, covered, selector))
}

func TestSavingATeamIsInReachWithoutScrollingAndHidesNoField(t *testing.T) {
	const save = "#team-form button.primary"
	deps := newDeps(t)
	setupContest(t, deps)
	addTeam(t, deps, 101, "r1", "Anna")
	addTeam(t, deps, 201, "r2", "Anne-Laure Baechler", "Jean-Baptiste Delacroix", "Marie Favre", "Zoé Pittet", "Paul Martin", "Luc Rochat", "Eva Blanc", "Max Dupont")
	for _, name := range []string{"Ali", "Alice", "Aline", "Albert", "Alban", "Alma", "Alix", "Alain", "Alexa"} {
		addParticipant(t, deps, name)
	}
	base := apptest.Serve(t, server.NewLocalhostRouter(deps), deps)
	l := laptop{openPage(t, 1024, 768)}
	saveInReach := func(when string) {
		t.Helper()
		if by := l.coveredBy(save); by != "" {
			t.Errorf("%s: Save is hidden by %s", when, by)
		}
	}
	unscrolled := func(when string) {
		t.Helper()
		if y := eval[float64](l.browserPage, `scrollY`); y != 0 {
			t.Errorf("%s: the page is scrolled by %.0f px", when, y)
		}
		saveInReach(when)
	}

	l.open(base+"/setup/teams?lang=fr&team=new", "#team-form")
	unscrolled("new team")
	l.open(base+"/setup/teams?lang=fr&team=201", "#team-form")
	unscrolled("eight members")

	l.do(chromedp.Focus("#team-number"))
	tab := func(way string, modifiers ...chromedp.KeyOption) {
		t.Helper()
		for steps := 0; ; steps++ {
			if by := eval[string](l.browserPage, `(`+covered+`)(document.activeElement)`); by != "" {
				t.Errorf("%s: %s is hidden by %s", way, eval[string](l.browserPage, `document.activeElement.id || document.activeElement.textContent`), by)
			}
			l.do(chromedp.KeyEvent(kb.Tab, modifiers...))
			if !eval[bool](l.browserPage, `document.getElementById("team-form").contains(document.activeElement)`) {
				if steps < 12 {
					t.Errorf("%s: only %d controls reached", way, steps+1)
				}
				return
			}
		}
	}
	tab("tabbing")
	l.do(chromedp.Focus(save))
	tab("tabbing back", chromedp.KeyModifiers(kb.ModifierShift))

	l.typeInto("#member-search", "al")
	l.waitFor(`document.querySelectorAll("#member-suggestions button").length === 8`)
	saveInReach("suggestions open")
	for _, selector := range []string{"#member-search", "#member-suggestions button:first-child", "#member-suggestions button:last-child"} {
		if by := l.coveredBy(selector); by != "" {
			t.Errorf("suggestions open: %s is hidden by %s", selector, by)
		}
	}

	l.typeInto("#member-search", "")
	l.typeInto("#team-number", "101")
	l.click(save)
	l.waitFor(`document.querySelector("#team-form .error") !== null`)
	unscrolled("error shown")
}
