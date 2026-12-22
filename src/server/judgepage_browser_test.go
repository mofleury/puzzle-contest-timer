package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

const judgePin = "424242"

// judgePageContest is a contest whose Solo round started now (90 min limit), with the Duo round not started.
func judgePageContest(t *testing.T, deps server.Deps) {
	t.Helper()
	setupContest(t, deps)
	addTeam(t, deps, 1, "r1", "Anna Martin")
	addTeam(t, deps, 2, "r1", "Paul Durand")
	addTeam(t, deps, 3, "r1", "Zoé Leroy")
	addTeam(t, deps, 4, "r2", "Duo team")
	record(t, deps,
		contest.JudgePinSet{Pin: judgePin},
		contest.RoundStarted{RoundID: "r1"},
	)
}

// phone drives the judge page on the smallest phone it supports (360 x 740 CSS pixels, portrait), in UTC so times read
// the same as in Go.
type phone struct {
	browserPage
	base string
	// workers holds a session on each service worker set offline, since closing it would drop the emulation.
	workers map[target.ID]context.Context
}

func newPhone(t *testing.T, deps server.Deps) phone {
	t.Helper()
	return newPhoneAt(t, apptest.Serve(t, server.NewLocalNetworkRouter(deps), deps))
}

// newPhoneAt is a phone opening the judge page at base, such as a fake tunnel in front of the app.
func newPhoneAt(t *testing.T, base string) phone {
	t.Helper()
	p := phone{browserPage: openPage(t, 360, 740, chromedp.EmulatePortrait), base: base, workers: map[target.ID]context.Context{}}
	p.do(chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, emulation.SetTimezoneOverride, emulation.SetTimezoneOverrideParams{TimezoneID: "UTC"})
		return err
	}))
	return p
}

// click taps like a finger and waits until the page has done what the tap asked: a tap's action is saved before it is
// shown, so what a check reads next would otherwise be the screen before the tap.
func (p phone) click(selector string) {
	p.t.Helper()
	p.browserPage.click(selector)
	p.waitFor(`!(+document.getElementById("app")?.dataset.pending > 0)`)
}

// keys taps digits on the keypad; "<" is the erase key.
func (p phone) keys(digits string) {
	p.t.Helper()
	for _, d := range digits {
		key := string(d)
		if d == '<' {
			key = "⌫"
		}
		p.click(fmt.Sprintf(`.keypad [data-key=%q]`, key))
	}
}

func (p phone) open(fragment string) {
	p.t.Helper()
	p.do(chromedp.Navigate(p.base + "/judge/" + fragment))
	p.waitFor(`document.querySelector("#signin-name, .tabs") !== null`)
}

func (p phone) signIn(name string) {
	p.t.Helper()
	p.open("#pin=" + judgePin)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), name))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)
}

func (p phone) tab(screen string) {
	p.t.Helper()
	p.click(fmt.Sprintf(`.tabs [data-screen=%q]`, screen))
}

// recordFinish taps TERMINÉ, opens the tap and confirms it with the number.
func (p phone) recordFinish(number string) {
	p.t.Helper()
	p.tab("finish")
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting button[data-act=open]") !== null`)
	p.click(`.row.waiting button[data-act=open]`)
	p.keys(number)
	p.click(`[data-act=confirm_finish]`)
}

// itemText is the text of Ma liste's row for the latest item whose first line starts with prefix.
func (p phone) itemText(prefix string) string {
	p.t.Helper()
	return eval[string](p.browserPage, fmt.Sprintf(`[...document.querySelectorAll("[data-item]")]
		.find(row => row.querySelector(".big").innerText.startsWith(%q))?.innerText ?? ""`, prefix))
}

// waitItem waits for a row with the badge want or, when no badge is worded so, containing it: "envoyé" is also in
// "non envoyé".
func (p phone) waitItem(prefix, want string) {
	p.t.Helper()
	p.waitFor(fmt.Sprintf(`[...document.querySelectorAll("[data-item]")]
		.filter(row => row.querySelector(".big").innerText.startsWith(%q))
		.some(row => %t ? row.querySelector(".badge").innerText === %q : row.innerText.includes(%q))`,
		prefix, strings.Contains(want, "envoyé"), want, want))
}

// fitsPhone fails when anything on the page reaches past the 360 px wide screen.
func (p phone) fitsPhone(screen string) {
	p.t.Helper()
	wide := eval[[]string](p.browserPage, `[...document.querySelectorAll("body *")]
		.filter(el => el.getClientRects().length && el.getBoundingClientRect().right > innerWidth + 0.5)
		.map(el => el.outerHTML.slice(0, 80))`)
	if len(wide) > 0 {
		p.t.Errorf("%s: wider than the screen: %v", screen, wide)
	}
	if width := eval[int](p.browserPage, `innerWidth`); width != 360 {
		p.t.Errorf("viewport %d px wide, want 360", width)
	}
}

func judgeFinishes(deps server.Deps) []contest.Report {
	var finishes []contest.Report
	for _, f := range deps.Contests.Current().State().Reports() {
		if f.Kind == contest.ReportFinish && f.Judge != "j-other" {
			finishes = append(finishes, f)
		}
	}
	return finishes
}

func TestJudgeJoinsFromTheQRCodeAndKeepsTheSignInWhenReopeningIt(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)

	p.open("#pin=" + judgePin)
	if eval[bool](p.browserPage, `document.querySelector("#signin-pin") !== null`) {
		t.Error("the PIN is asked although the QR URL carries it")
	}
	if lang := eval[string](p.browserPage, `document.documentElement.lang`); lang != "fr" {
		t.Errorf("page language %q, want fr by default", lang)
	}
	p.fitsPhone("sign-in")
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-name"), "Léa"))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)

	if name := p.text(".top .name"); name != "Juge : Léa" {
		t.Errorf("header name %q", name)
	}
	if href := eval[string](p.browserPage, `location.href`); strings.Contains(href, "#") || strings.Contains(href, judgePin) {
		t.Errorf("the address bar still shows the fragment: %s", href)
	}
	judges := contest.SignedInJudges(deps.Contests.Current().State())
	if len(judges) != 1 || judges[0].Name != "Léa" {
		t.Fatalf("signed-in judges %+v, want Léa", judges)
	}

	p.recordFinish("1")
	p.tab("finish")
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 1`)

	p.do(chromedp.Navigate("about:blank"))
	p.open("#pin=" + judgePin)
	p.waitFor(`document.querySelector(".tabs") !== null`)
	if href := eval[string](p.browserPage, `location.href`); strings.Contains(href, "#") {
		t.Errorf("the address bar still shows the fragment after reopening: %s", href)
	}
	if n := len(contest.SignedInJudges(deps.Contests.Current().State())); n != 1 {
		t.Errorf("%d sign-ins after reopening the QR URL, want the first one kept", n)
	}
	if rows := eval[int](p.browserPage, `document.querySelectorAll(".row.waiting").length`); rows != 1 {
		t.Errorf("%d waiting taps after reopening, want 1", rows)
	}
	p.tab("list")
	p.waitItem("1 ·", "envoyé")
}

func TestJudgeWithoutTheQRCodeTypesThePin(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)

	p.open("")
	p.do(
		chromedp.SendKeys(chromedp.CSS("#signin-name"), "Marc"),
		chromedp.SendKeys(chromedp.CSS("#signin-pin"), "000000"),
	)
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".signin-error").innerText.includes("PIN incorrect")`)
	p.run(`document.querySelector("#signin-pin").value = ""`)
	p.do(chromedp.SendKeys(chromedp.CSS("#signin-pin"), judgePin))
	p.click(`.signin button[type=submit]`)
	p.waitFor(`document.querySelector(".tabs") !== null`)
	if n := len(contest.SignedInJudges(deps.Contests.Current().State())); n != 1 {
		t.Errorf("%d sign-ins, want 1", n)
	}
}

func TestJudgeRecordsAFinishAndAnUnknownNumber(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting") !== null`)
	p.fitsPhone("finish screen with a waiting tap")
	p.click(`.row.waiting button[data-act=open]`)
	p.keys("2")
	if names := p.text(".team .names"); names != "Paul Durand" {
		t.Errorf("name line %q, want Paul Durand", names)
	}
	if label := p.text(".confirm"); label != "Valider" {
		t.Errorf("confirm key %q, want Valider", label)
	}
	p.click(`[data-act=confirm_finish]`)
	p.waitFor(`document.querySelector("#toast").innerText.startsWith("2 · ")`)
	p.waitItem("2 ·", "envoyé")
	finishes := judgeFinishes(deps)
	if len(finishes) != 1 || finishes[0].Number != 2 {
		t.Fatalf("logged finishes %+v, want one for 2", finishes)
	}

	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting") !== null`)
	p.click(`.row.waiting button[data-act=open]`)
	keypadTop := eval[float64](p.browserPage, `document.querySelector(".keypad").getBoundingClientRect().top`)
	p.keys("77")
	if line := p.text(".team"); line != "Numéro absent de la liste" {
		t.Errorf("name line %q for an unknown number, want the reason", line)
	}
	if warning := p.text(".warns"); !strings.Contains(warning, "77 n'est pas dans la liste. Vérifiez le badge.") {
		t.Errorf("warning %q", warning)
	}
	if label := p.text(".confirm"); label != "Valider quand même" {
		t.Errorf("confirm key %q, want Valider quand même", label)
	}
	if top := eval[float64](p.browserPage, `document.querySelector(".keypad").getBoundingClientRect().top`); top != keypadTop {
		t.Errorf("the keypad moved from %v to %v when the warning showed", keypadTop, top)
	}
	p.fitsPhone("number pad with a warning")
	p.click(`[data-act=confirm_finish]`)
	p.tab("list")
	p.waitItem("77 ·", "envoyé, signalé")
	if got := p.itemText("77 ·"); !strings.Contains(got, "77 n'est pas dans la liste des équipes.") {
		t.Errorf("Ma liste row %q, want the unknown number worded", got)
	}
}

func TestPadMovesToTheOldestWaitingTapAfterConfirming(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 1`)
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 2`)
	if tab := p.text(`.tabs .on`); tab != "Terminé (2)" {
		t.Errorf("tab %q, want Terminé (2)", tab)
	}
	firstTap := p.text(".row.waiting .big")
	p.click(`.row.waiting button[data-act=open]`)
	if shown := p.text(".tap-time .big"); shown != firstTap {
		t.Errorf("pad opened on %q, want the oldest tap %q", shown, firstTap)
	}
	p.keys("1")
	p.click(`[data-act=confirm_finish]`)
	p.waitFor(`document.querySelector("[data-display=number]")?.innerText.trim() === ""`)
	if others := p.text(".entry-head .grow"); others != "" {
		t.Errorf("pad says %q, want no other tap waiting", others)
	}
	p.click(`[data-act="nav"][data-screen="back"]`)
	if rows := eval[int](p.browserPage, `document.querySelectorAll(".row.waiting").length`); rows != 1 {
		t.Errorf("%d waiting taps, want the second one left", rows)
	}
}

func TestJudgeFixesAndDeletesOwnFinishesAndWaitingTaps(t *testing.T) {
	deps := newFastDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.recordFinish("1")
	p.tab("list")
	p.waitItem("1 ·", "envoyé")
	first := judgeFinishes(deps)[0]

	p.click(`[data-item] [data-act=fix]`)
	if shown := p.text("[data-display=number]"); shown != "1" {
		t.Errorf("Corriger opened the pad with %q, want 1", shown)
	}
	p.keys("<3")
	p.click(`[data-act="nav"][data-screen="back"]`)
	if n := eval[int](p.browserPage, `document.querySelectorAll("[data-item]").length`); n != 1 {
		t.Errorf("‹ Retour from a fix left %d items, want 1", n)
	}
	p.click(`[data-item] [data-act=fix]`)
	p.keys("<3")
	if label := p.text(".confirm"); label != "Enregistrer" {
		t.Errorf("confirm key %q while fixing, want Enregistrer", label)
	}
	p.click(`[data-act=confirm_finish]`)
	p.waitItem("3 ·", "envoyé")
	p.waitItem("1 ·", "corrigé")
	state := deps.Contests.Current().State()
	if _, cancelled := cancelledFinishes(state)[first.ID]; !cancelled {
		t.Errorf("the fixed finish %s is not cancelled on the laptop", first.ID)
	}
	var fixed *contest.Report
	for _, f := range judgeFinishes(deps) {
		if f.Number == 3 {
			fixed = &f
		}
	}
	if fixed == nil || !fixed.TapTime.Equal(first.TapTime) {
		t.Fatalf("fixed finish %+v, want number 3 with the tap time %s", fixed, first.TapTime)
	}

	p.click(`[data-item] [data-act=cancel]`)
	if label := p.text(`[data-item] [data-act=cancel]`); label != "Supprimer ?" {
		t.Errorf("first tap on Supprimer shows %q, want Supprimer ?", label)
	}
	p.click(`[data-item] [data-act=cancel]`)
	p.waitItem("3 ·", "supprimé")
	p.waitFor(`document.querySelector(".pill.ok") !== null`)
	if _, cancelled := cancelledFinishes(deps.Contests.Current().State())[fixed.ID]; !cancelled {
		t.Errorf("Supprimer did not cancel %s on the laptop", fixed.ID)
	}
	p.tab("finish")
	if tab := p.text(".tabs .on"); !strings.HasPrefix(tab, "Terminé") {
		t.Fatalf("tab %q, want Terminé", tab)
	}
	if rows := eval[int](p.browserPage, `document.querySelectorAll(".row.waiting").length`); rows != 0 {
		t.Errorf("%d waiting taps after Supprimer, want none", rows)
	}

	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 1`)
	p.click(`.row.waiting [data-act=delete_waiting]`)
	if label := p.text(`.row.waiting [data-act=delete_waiting]`); label != "Supprimer ?" {
		t.Errorf("first tap on the bin shows %q, want Supprimer ?", label)
	}
	p.waitFor(`document.querySelector(".row.waiting [data-act=delete_waiting]").innerText === "🗑"`)
	p.click(`.row.waiting [data-act=delete_waiting]`)
	p.click(`.row.waiting [data-act=delete_waiting]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 0`)
	if n := len(deps.Contests.Current().State().Messages); n != 4 {
		t.Errorf("%d judge messages on the laptop, want 4 (a waiting tap is never sent)", n)
	}
}

func cancelledFinishes(state contest.State) map[string]bool {
	cancelled := map[string]bool{}
	for _, c := range state.Cancels {
		cancelled[c.FinishID] = true
	}
	return cancelled
}

func TestJudgeCountsPiecesPlacedOrRemaining(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.tab("count")
	p.keys("2")
	if names := p.text(".team .names"); names != "Paul Durand" {
		t.Errorf("name line %q, want Paul Durand", names)
	}
	p.click(`[data-act=count_next]`)
	p.click(`[data-act=count_mode][data-mode=remaining]`)
	p.keys("120")
	if derived := p.text(".derived"); derived != "= 380 posées sur 500" {
		t.Errorf("derived %q", derived)
	}
	if label := p.text(".confirm"); label != "Valider quand même" {
		t.Errorf("confirm key %q before the time limit, want Valider quand même", label)
	}
	p.fitsPhone("count screen")
	p.click(`[data-act=confirm_count]`)
	p.waitItem("Comptage 2 · 120 restantes", "envoyé, signalé")
	if got := p.itemText("Comptage 2"); !strings.Contains(got, "Compté avant la fin du temps de Solo") {
		t.Errorf("count row %q, want the early flag worded", got)
	}

	p.keys("2")
	p.click(`[data-act=count_next]`)
	p.click(`[data-act=count_mode][data-mode=placed]`)
	p.keys("400")
	if warning := p.text(".warns"); !strings.Contains(warning, "Vous avez déjà compté 2 : 120 restantes.") {
		t.Errorf("warning %q, want the earlier count", warning)
	}
	p.click(`[data-act=confirm_count]`)
	p.waitItem("Comptage 2 · 400 posées", "envoyé, signalé")
	p.waitItem("Comptage 2 · 120 restantes", "remplacé")

	counts := map[string]contest.Report{}
	for _, c := range contest.LiveCounts(deps.Contests.Current().State()) {
		counts[c.Mode] = c
	}
	if c := counts[contest.CountRemaining]; c.Number != 2 || c.Pieces != 120 {
		t.Errorf("remaining count %+v", c)
	}
	if c := counts[contest.CountPlaced]; c.Number != 2 || c.Pieces != 400 {
		t.Errorf("placed count %+v", c)
	}
}

func TestFlagIsWordedUnderItsItemInMaListe(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	start := deps.Contests.Current().State().Rounds[0].Start()
	otherAt := start
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j-other", Name: "Anna", TokenHash: "x"},
		contest.FinishRecorded{FinishID: "f-anna", Number: 1, TapTime: otherAt, Judge: "j-other"},
	)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.recordFinish("1")
	p.tab("list")
	p.waitItem("1 ·", "envoyé, signalé")
	want := fmt.Sprintf("1 déjà terminé, par Anna à %s.", otherAt.UTC().Format("15:04:05"))
	if got := p.itemText("1 ·"); !strings.Contains(got, want) {
		t.Errorf("Ma liste row %q, want %q", got, want)
	}
	layout := eval[map[string]float64](p.browserPage, `(() => {
		const row = document.querySelector("[data-item]");
		const flag = row.querySelector(".flag").getBoundingClientRect();
		const actions = row.querySelector(".actions").getBoundingClientRect();
		const big = row.querySelector(".grow").getBoundingClientRect();
		return {flagWidth: flag.width, rowWidth: row.clientWidth, flagTop: flag.top, bigBottom: big.bottom,
			actionsTop: actions.top, flagBottom: flag.bottom};
	})()`)
	if layout["flagWidth"] < layout["rowWidth"]-24 || layout["flagTop"] < layout["bigBottom"] || layout["actionsTop"] < layout["flagBottom"] {
		t.Errorf("the flag is not full width under its item with the actions below: %v", layout)
	}
	p.fitsPhone("Ma liste with a flag")

	p.click(`.top [data-act=lang]`)
	p.waitFor(`document.documentElement.lang === "en"`)
	want = fmt.Sprintf("1 already finished, by Anna at %s.", otherAt.UTC().Format("15:04:05"))
	if got := p.itemText("1 ·"); !strings.Contains(got, want) || !strings.Contains(got, "sent, flagged") {
		t.Errorf("English row %q, want %q", got, want)
	}
	p.open("")
	if tab := p.text(".tabs .on"); tab != "My list" && tab != "Finish" {
		t.Errorf("after a reload the tab reads %q, want the English kept", tab)
	}
}

func TestEveryActionIsSavedOnThePhoneBeforeItIsShown(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p := newPhone(t, deps)
	p.signIn("Léa")

	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector(".row.waiting") !== null`)
	saved := eval[string](p.browserPage, `new Promise((resolve, reject) => {
		const open = indexedDB.open("puzzle-judge");
		open.onerror = () => reject(open.error);
		open.onsuccess = () => {
			const get = open.result.transaction("kv").objectStore("kv").get("judge");
			get.onsuccess = () => resolve(JSON.stringify(get.result));
		};
	})`)
	var judge struct {
		Waiting []struct{ ID string } `json:"waiting"`
	}
	if err := json.Unmarshal([]byte(saved), &judge); err != nil || len(judge.Waiting) != 1 {
		t.Errorf("IndexedDB holds %s, want the waiting tap (%v)", saved, err)
	}

	p.run(`
		window.realTransaction = IDBDatabase.prototype.transaction;
		IDBDatabase.prototype.transaction = function () { throw new DOMException("disk full", "QuotaExceededError"); };
		console.error = () => {};`)
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelector("#toast").innerText.includes("Impossible d'enregistrer")`)
	if rows := eval[int](p.browserPage, `document.querySelectorAll(".row.waiting").length`); rows != 1 {
		t.Errorf("%d waiting taps shown while the phone could not save, want only the saved one", rows)
	}
	p.run(`IDBDatabase.prototype.transaction = window.realTransaction`)
	p.click(`[data-act=tap]`)
	p.waitFor(`document.querySelectorAll(".row.waiting").length === 2`)
}

// The reducer's rules that the screens do not show directly, checked in the browser on the module the page loads.
func TestJudgeReducerInTheBrowser(t *testing.T) {
	deps := newDeps(t)
	p := newPhone(t, deps)
	p.do(chromedp.Navigate(p.base + "/judge/judge.css"))
	failures := eval[[]string](p.browserPage, `(async () => {
		const J = await import("/judge/judge.js");
		const failures = [];
		const check = (what, got, want) => {
			if (JSON.stringify(got) !== JSON.stringify(want)) failures.push(what + ": got " + JSON.stringify(got) + ", want " + JSON.stringify(want));
		};
		const run = (s, ...actions) => actions.reduce(J.reduce, s);

		let s = run(J.initial(), {type: "tap", id: "w1", at: 10000}, {type: "tap", id: "w2", at: 5000});
		check("a tap never opens the pad", s.screen, "finish");
		s = run(s, {type: "open_waiting", id: "w1"}, {type: "adjust", delta: -1000}, {type: "adjust", delta: -5000});
		check("adjustments add up from the tap time", J.current(s).adjustedTime, 4000);
		check("the judge tap time never changes", J.current(s).tapTime, 10000);
		s = run(s, {type: "undo_adjust"});
		check("undo drops the adjustment", J.current(s).adjustedTime, null);
		s = run(s, ...["0", "0", "1", "2", "3", "4", "5"].map(key => ({type: "key", key})));
		check("leading zeros dropped, 4 digits at most", s.draft.number, "1234");
		s = run(s, {type: "key", key: "⌫"}, {type: "confirm_finish", id: "f1", cancelId: "c0", at: 11000});
		check("confirm queues the finish", s.outbox.map(i => [i.kind, i.number, i.tapTime, i.status]), [["finish", 123, 10000, "not_sent"]]);
		check("the pad moves to the oldest waiting tap", [s.screen, s.editing], ["number", "w2"]);
		s = run(s, {type: "delete_waiting", id: "w2"});
		check("deleting the tap on the pad goes back to Terminé", [s.screen, s.editing, s.waiting.length], ["finish", null, 0]);
		check("a waiting tap is never queued", s.outbox.length, 1);

		const confirmEmpty = run(J.initial(), {type: "tap", id: "w", at: 1}, {type: "open_waiting", id: "w"}, {type: "key", key: "0"});
		check("number 0 cannot be confirmed", J.reduce(confirmEmpty, {type: "confirm_finish", id: "x", cancelId: "y", at: 2}), confirmEmpty);

		s = run(s, {type: "reply", results: {f1: {status: "flagged", flag: {code: "dup"}}}, taps: [], laptopTime: 20000, rtt: 400, phoneAt: 21000});
		check("the reply sets status and flag", [s.outbox[0].status, s.outbox[0].flag.code], ["flagged", "dup"]);
		check("clock gap allows half the round trip", s.clockGap, 800);
		check("nothing unsent", J.unsent(s).length, 0);
		let c = run(J.initial(), {type: "clock", taps: [], laptopTime: 10000, rtt: 200, phoneAt: 11200});
		c = run(c, {type: "send_started"}, {type: "unreachable", at: 5}, {type: "send_ended"});
		check("a failed send makes the laptop unreachable", [J.laptopUnreachable(c), c.sending], [true, false]);
		c = run(c, {type: "clock", taps: [], laptopTime: NaN, rtt: 0, phoneAt: 6});
		check("any reply clears it; one without the laptop time keeps the gap", [J.laptopUnreachable(c), c.clockGap], [false, 1100]);
		c = run(c, {type: "unreachable", at: 7});
		check("a failed contest data GET makes the laptop unreachable", J.laptopUnreachable(c), true);
		s = run(s, {type: "reply", results: {f1: {status: "signed_out"}}, taps: [], laptopTime: 0, rtt: 0, phoneAt: 0});
		check("a signed-out item stays to send", J.unsent(s).map(i => i.id), ["f1"]);

		s = run(s, {type: "fix_open", of: "f1", returnTo: "list"}, {type: "key", key: "⌫"}, {type: "nav", screen: "back"});
		check("Retour from a fix changes nothing", [s.screen, s.outbox.length], ["list", 1]);
		s = run(s, {type: "fix_open", of: "f1", returnTo: "list"}, {type: "key", key: "⌫"},
			{type: "confirm_finish", id: "f2", cancelId: "c1", at: 30000});
		check("a fix queues a cancel and a finish with the same tap time",
			s.outbox.slice(1).map(i => [i.kind, i.of ?? i.number, i.tapTime ?? null]), [["cancel", "f1", null], ["finish", 12, 10000]]);
		check("a fix returns where it started", s.screen, "list");
		check("a cancelled finish cannot be fixed again", J.reduce(s, {type: "fix_open", of: "f1", returnTo: "list"}), s);
		s = run(s, {type: "cancel_finish", of: "f2", id: "c2", at: 31000});
		check("Supprimer queues a cancel and brings back no tap", [s.outbox.at(-1).kind, s.waiting.length], ["cancel", 0]);
		check("a second Supprimer does nothing", J.reduce(s, {type: "cancel_finish", of: "f2", id: "c3", at: 32000}), s);

		s = run(J.initial(), {type: "nav", screen: "count"}, {type: "key", key: "7"}, {type: "count_field", field: "pieces"},
			{type: "count_mode", mode: "remaining"}, {type: "key", key: "4"}, {type: "key", key: "0"},
			{type: "confirm_count", id: "k1", at: 1000}, {type: "key", key: "7"}, {type: "count_field", field: "pieces"},
			{type: "key", key: "5"}, {type: "confirm_count", id: "k2", at: 2000});
		check("counts keep their mode", s.outbox.map(i => [i.number, i.pieces, i.mode]), [[7, 40, "remaining"], [7, 5, "remaining"]]);
		check("a recount replaces the earlier count", s.outbox.map(i => J.isReplaced(s, i)), [true, false]);

		const gapOf = s => [s.clockGap, s.clockGapError];
		const measure = (gap, rtt, taps = []) => ({type: "clock", taps, laptopTime: 1e6, rtt, phoneAt: 1e6 + gap + rtt / 2});
		c = run(J.initial(), measure(-3000, 80));
		check("a phone behind has a negative gap, wrong by half the round trip and the rounding", gapOf(c), [-3000, 41]);
		check("a slow reply that agrees does not replace a better measure", gapOf(run(c, measure(-1200, 4000))), [-3000, 41]);
		check("a slow reply too far off to agree does", gapOf(run(c, measure(5000, 4000))), [5000, 2001]);
		check("a better measure replaces a slow one", gapOf(run(J.initial(), measure(-1200, 4000), measure(-3000, 80))), [-3000, 41]);
		check("a gap saved without its error gives way to any measure within the reply timeout", gapOf(run(J.initial({clockGap: 300}), measure(0, 9000))), [0, 4501]);

		const tapFacts = w => [w.tapTime, w.phoneTapTime, w.clockGap, w.clockGapError, w.nextClockGap ?? null, w.nextClockGapError ?? null];
		c = run(c, {type: "tap", id: "t1", at: 50000});
		check("a tap is put on the laptop's clock with the gap known", tapFacts(c.waiting[0]), [53000, 50000, -3000, 41, null, null]);
		check("a measure asked for before the tap does not check it", J.unchecked(run(c, measure(9000, 80))), ["t1"]);
		c = run(c, measure(9000, 100, ["t1"]), {type: "tap", id: "t2", at: 70000}, measure(9000, 80, ["t1", "t2"]));
		check("the first measure after the tap checks it and moves no time; the next tap has the new gap",
			c.waiting.map(tapFacts), [[53000, 50000, -3000, 41, 9000, 51], [61000, 70000, 9000, 51, 9000, 41]]);
		c = run(c, {type: "open_waiting", id: "t1"}, {type: "adjust", delta: -5000}, {type: "key", key: "1"},
			{type: "confirm_finish", id: "g1", cancelId: "x", at: 80000}, {type: "nav", screen: "back"},
			{type: "fix_open", of: "g1", returnTo: "list"}, {type: "key", key: "2"}, {type: "confirm_finish", id: "g2", cancelId: "x2", at: 90000});
		const [old, , fix] = c.outbox;
		check("an adjustment is on the laptop's clock", old.adjustedTime, 48000);
		check("a finish keeps the facts of its tap", tapFacts(old), [53000, 50000, -3000, 41, 9000, 51]);
		check("a fix reuses the times as they are", [...tapFacts(fix), fix.adjustedTime], [...tapFacts(old), old.adjustedTime]);

		const { toWire } = await import("/judge/api.js");
		const oldTap = {id: "o", tapTime: 50000, adjustedTime: null};
		const oldFinish = {id: "of", kind: "finish", number: 7, tapTime: 40000, adjustedTime: null, clockGap: -700, madeAt: 41000, status: "not_sent", flag: null};
		c = run(J.initial({waiting: [oldTap], outbox: [oldFinish], clockGap: -700}), measure(-3000, 80, ["o", "of"]));
		check("what an earlier version recorded is left as it was", [c.waiting[0], c.outbox[0], J.needsCheck([...c.waiting, ...c.outbox])], [oldTap, oldFinish, false]);
		check("and sent as it was", toWire(c.outbox[0]),
			{id: "of", kind: "finish", number: 7, tap_time: "1970-01-01T00:00:40.000Z", adjusted_time: "", clock_gap_ms: -700});
		c = run(c, {type: "open_waiting", id: "o"}, {type: "key", key: "8"}, {type: "confirm_finish", id: "o8", cancelId: "x", at: 60000},
			{type: "fix_open", of: "of", returnTo: "list"}, {type: "key", key: "9"}, {type: "confirm_finish", id: "o79", cancelId: "x9", at: 61000});
		check("its tap confirmed, and its finish fixed, keep the phone's time uncorrected",
			c.outbox.filter(i => i.kind === "finish").map(toWire).map(w => [w.number, w.tap_time, w.phone_tap_time ?? null]),
			[[7, "1970-01-01T00:00:40.000Z", null], [8, "1970-01-01T00:00:50.000Z", null], [79, "1970-01-01T00:00:40.000Z", null]]);
		check("a count is on the laptop's clock", run(J.initial({clockGap: -3000}), {type: "nav", screen: "count"}, {type: "key", key: "7"},
			{type: "count_field", field: "pieces"}, {type: "key", key: "4"}, {type: "confirm_count", id: "k", at: 50000}).outbox[0].madeAt, 53000);

		const fresh = run(J.initial({clockGap: 300}), {type: "contest_seen", contestId: "A"});
		check("a phone with no contest takes the laptop's", [fresh.contestId, J.foreignCount(J.initial(), "A")], ["A", 0]);
		const unstamped = run(J.initial({clockGap: 300}), {type: "tap", id: "w", at: 1});
		check("records of no known contest are another contest's", J.foreignCount(unstamped, "A"), 1);
		const seen = run(unstamped, {type: "contest_seen", contestId: "A"});
		check("seeing a contest deletes records of no known contest, keeps the clock gap",
			[seen.contestId, seen.waiting.length, seen.outbox.length, seen.clockGap], ["A", 0, 0, 300]);
		const switched = run(seen, {type: "tap", id: "w2", at: 3}, {type: "contest_seen", contestId: "B"});
		check("another contest deletes the records", [switched.contestId, switched.waiting.length], ["B", 0]);
		return failures;
	})()`)
	for _, f := range failures {
		t.Error(f)
	}
}

func TestJudgeSenderInTheBrowser(t *testing.T) {
	p := newPhone(t, newDeps(t))
	p.do(chromedp.Navigate(p.base + "/judge/judge.css"))
	failures := eval[[]string](p.browserPage, `(async () => {
		const { makeSender } = await import("/judge/sender.js");
		const failures = [];
		const check = (what, got, want) => {
			if (JSON.stringify(got) !== JSON.stringify(want)) failures.push(what + ": got " + JSON.stringify(got) + ", want " + JSON.stringify(want));
		};
		// A macrotask: every promise of the sender settles before it.
		const settle = () => new Promise(resolve => setTimeout(resolve, 0));
		const fakeClock = () => {
			let now = 0, nextId = 1;
			const timers = new Map();
			return {
				setTimeout: (f, ms) => { timers.set(nextId, { at: now + ms, f }); return nextId++; },
				clearTimeout: id => { timers.delete(id); },
				pending: () => timers.size,
				async advance(ms) {
					const end = now + ms;
					for (;;) {
						const [id, due] = [...timers].filter(([, t]) => t.at <= end).sort((a, b) => a[1].at - b[1].at)[0] ?? [];
						if (!due) break;
						timers.delete(id);
						now = due.at;
						due.f();
						await settle();
					}
					now = end;
				},
			};
		};
		// A page whose sends answer in turn: "ok" sends everything, "fail" nothing, "more" sends and finds new items
		// queued meanwhile, "signed_out" signs the judge out.
		const page = ({ unsent = 1, answers = [] } = {}) => {
			const p = { unsent, ready: true, signedOut: false, visible: true, sends: 0, clock: fakeClock() };
			p.sender = makeSender({
				retryMs: 1000, clock: p.clock,
				ready: () => p.ready, hasUnsent: () => p.unsent > 0, signedOut: () => p.signedOut, visible: () => p.visible,
				sendOnce: async () => {
					p.sends++;
					const answer = answers.shift() ?? "fail";
					if (answer === "ok") p.unsent = 0;
					if (answer === "signed_out") p.signedOut = true;
					return answer === "more";
				},
			});
			return p;
		};

		let p = page({ unsent: 0 });
		await p.sender.send();
		await p.clock.advance(5000);
		check("an empty outbox is never sent, nor retried", [p.sends, p.clock.pending()], [0, 0]);

		p = page();
		p.ready = false;
		await p.sender.send();
		check("nothing is sent while not ready", p.sends, 0);

		p = page({ answers: ["ok"] });
		await p.sender.send();
		check("a trigger sends at once; all sent, no retry", [p.sends, p.clock.pending()], [1, 0]);

		p = page({ answers: ["more", "ok"] });
		await p.sender.send();
		check("items queued during a send go at once after it", [p.sends, p.clock.pending()], [2, 0]);

		p = page({ answers: ["fail", "ok"] });
		await p.sender.send();
		await p.clock.advance(999);
		check("no retry before the delay", p.sends, 1);
		await p.clock.advance(1);
		check("a failed send is retried after the delay, then stops once all is sent", [p.sends, p.clock.pending()], [2, 0]);

		p = page();
		await p.sender.send();
		await p.clock.advance(3000);
		check("the retries go on while the sends fail", [p.sends, p.clock.pending()], [4, 1]);

		p = page({ answers: ["fail", "fail", "ok"] });
		await p.sender.send();
		await p.clock.advance(500);
		await p.sender.send();
		check("a trigger before the retry sends at once", p.sends, 2);
		await p.clock.advance(999);
		check("and the wait for the retry starts again from it", p.sends, 2);
		await p.clock.advance(1);
		check("the retry after the trigger", p.sends, 3);

		p = page({ answers: ["fail", "ok"] });
		await p.sender.send();
		p.visible = false;
		await p.clock.advance(5000);
		check("a hidden page does not retry", [p.sends, p.clock.pending()], [1, 0]);
		p.visible = true;
		await p.sender.send();
		check("the page shown again sends at once", p.sends, 2);

		p = page({ answers: ["signed_out"] });
		await p.sender.send();
		await p.clock.advance(5000);
		check("a signed-out judge is not retried", [p.sends, p.clock.pending()], [1, 0]);
		await p.sender.send();
		check("a trigger still sends while signed out", p.sends, 2);
		return failures;
	})()`)
	for _, f := range failures {
		t.Error(f)
	}
}

func TestEveryRouterServesTheJudgePageUnderJudge(t *testing.T) {
	deps := newDeps(t)
	for name, router := range map[string]http.Handler{
		"localhost":     server.NewLocalhostRouter(deps),
		"local network": server.NewLocalNetworkRouter(deps),
		"tunnel":        server.NewTunnelRouter(deps),
	} {
		t.Run(name, func(t *testing.T) {
			assertPage(t, get(t, router, "/judge/"), http.StatusOK, `id="judge-texts"`, `"judge.finish_button":"TERMINÉ"`, `"judge.finish_button":"FINISH"`)
			for _, file := range []string{"app.js", "judge.js", "store.js", "api.js", "i18n.js", "view.js", "sender.js", "sw.js"} {
				res := get(t, router, "/judge/"+file)
				if res.Code != http.StatusOK || !strings.Contains(res.Header().Get("Content-Type"), "javascript") {
					t.Errorf("/judge/%s: %d %s", file, res.Code, res.Header().Get("Content-Type"))
				}
			}
		})
	}
}
