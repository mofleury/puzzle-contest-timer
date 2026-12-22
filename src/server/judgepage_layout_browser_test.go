// The judge page's layout on a small phone in French: every tap lands where the judge aimed, and what they need to
// read is visible.
package server_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

type point struct{ X, Y float64 }

// newSmallPhone is a signed-in phone of 360 x 640, with the laptop it reaches.
func newSmallPhone(t *testing.T, deps server.Deps) (phone, *apptest.Server) {
	t.Helper()
	laptop := apptest.StartServer(t, server.NewLocalNetworkRouter(deps), deps.Log)
	p := newPhoneAt(t, laptop.URL)
	p.do(chromedp.EmulateViewport(360, 640, chromedp.EmulatePortrait))
	p.signIn("Léa")
	p.waitFor(allSent)
	return p, laptop
}

func (p phone) centre(selector string) point {
	p.t.Helper()
	return eval[point](p.browserPage, fmt.Sprintf(`(() => {
		const box = document.querySelector(%q).getBoundingClientRect();
		return {X: box.x + box.width / 2, Y: box.y + box.height / 2};
	})()`, selector))
}

// press presses a point of the screen: what is drawn there gets it, whatever the page has underneath.
func (p phone) press(at point) {
	p.t.Helper()
	p.do(chromedp.MouseClickXY(at.X, at.Y))
}

func (p phone) settled() {
	p.t.Helper()
	p.waitFor(`!(+document.getElementById("app").dataset.pending > 0)`)
}

// queueOffline records a finish the laptop, stopped, cannot get.
func (p phone) queueOffline(laptop *apptest.Server, number string) {
	p.t.Helper()
	laptop.Stop()
	p.recordFinish(number)
	p.waitFor(unreachableLine)
}

// openPad taps TERMINÉ and opens the number pad on the tap.
func (p phone) openPad() {
	p.t.Helper()
	p.tab("finish")
	p.click(`[data-act=tap]`)
	p.click(`.row.waiting button[data-act=open]`)
}

func (p phone) scrollTop() float64 {
	p.t.Helper()
	return eval[float64](p.browserPage, `document.querySelector(".main").scrollTop`)
}

const (
	toastShown      = `!document.getElementById("toast").hidden`
	toastOverKeypad = `(() => {
		const toast = document.getElementById("toast").getBoundingClientRect();
		return [...document.querySelectorAll(".keypad button")].filter(key => {
			const box = key.getBoundingClientRect();
			return box.top < toast.bottom && box.bottom > toast.top && box.left < toast.right && box.right > toast.left;
		}).map(key => key.innerText);
	})()`
)

func TestJudgeDigitsTypedRightAfterAConfirmAreAllTaken(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p, laptop := newSmallPhone(t, deps)

	confirmThenType := func(t *testing.T, display string) {
		t.Helper()
		p.t = t
		keys := map[rune]point{}
		for _, digit := range "0127" {
			keys[digit] = p.centre(fmt.Sprintf(`.keypad [data-key="%c"]`, digit))
		}
		p.press(p.centre(".keypad .confirm"))
		p.waitFor(toastShown)
		p.settled()
		for _, digit := range "2107" {
			p.press(keys[digit])
		}
		p.settled()
		if !eval[bool](p.browserPage, toastShown) {
			t.Fatal("the message was gone before the last digit")
		}
		if typed := p.text(display); typed != "2107" {
			t.Errorf("2107 typed right after a confirm gave %q", typed)
		}
		if hidden := eval[[]string](p.browserPage, toastOverKeypad); len(hidden) > 0 {
			t.Errorf("the message %q is over the keys %q", p.text("#toast"), hidden)
		}
		p.fitsPhone("the message")
	}
	count := func(t *testing.T) {
		t.Helper()
		p.t = t
		p.tab("finish")
		p.tab("count")
		p.click(`[data-act=count_field][data-field=number]`)
		p.keys("<<<<1234")
		p.click(`[data-act=count_next]`)
		p.click(`[data-act=count_mode][data-mode=remaining]`)
		p.keys("<<<<<10000")
	}
	finish := func(t *testing.T) {
		t.Helper()
		p.t = t
		p.tab("finish")
		p.click(`[data-act=tap]`)
		p.click(`[data-act=tap]`)
		p.click(`.row.waiting button[data-act=open]`)
		p.keys("2")
	}
	t.Run("count", func(t *testing.T) {
		count(t)
		confirmThenType(t, "[data-display=count-number]")
	})
	t.Run("finish, another tap waiting", func(t *testing.T) {
		finish(t)
		confirmThenType(t, "[data-display=number]")
	})
	t.Run("laptop unreachable", func(t *testing.T) {
		p.t = t
		p.queueOffline(laptop, "3")
		count(t)
		confirmThenType(t, "[data-display=count-number]")
		finish(t)
		confirmThenType(t, "[data-display=number]")
	})
	t.Run("the longest message", func(t *testing.T) {
		p.t = t
		p.run(`IDBDatabase.prototype.transaction = function () { throw new DOMException("disk full", "QuotaExceededError"); };
			console.error = () => {};`)
		p.click(`[data-act=adjust]`)
		p.waitFor(`document.getElementById("toast").innerText.includes("Impossible d'enregistrer")`)
		if hidden := eval[[]string](p.browserPage, toastOverKeypad); len(hidden) > 0 {
			t.Errorf("the message is over the keys %q", hidden)
		}
	})
}

func TestARedrawOfTheJudgesListLeavesItUnderTheFinger(t *testing.T) {
	deps := newFastDeps(t)
	deps.Timings.JudgeRetry = time.Minute
	judgePageContest(t, deps)
	p, laptop := newSmallPhone(t, deps)
	record := func() {
		for _, number := range []string{"1", "2", "3", "77"} {
			p.recordFinish(number)
		}
	}
	record()
	record()
	p.waitFor(allSent)
	laptop.Stop()
	record()
	p.waitFor(notSent(4))
	p.waitFor(unreachableLine)
	p.tab("list")
	p.waitFor("!(" + toastShown + ")")
	p.run(`document.querySelector(".main").scrollTop = 341`)
	before := p.scrollTop()

	id := eval[string](p.browserPage, `[...document.querySelectorAll(".item [data-act=cancel]")]
		.find(button => button.getBoundingClientRect().top > 250).dataset.id`)
	button := fmt.Sprintf(`.item [data-act=cancel][data-id="%s"]`, id)
	row := fmt.Sprintf(`document.querySelector('[data-item="%s"]').getBoundingClientRect().top`, id)
	finger, rowTop := p.centre(button), eval[float64](p.browserPage, row)
	underFinger := fmt.Sprintf(`document.elementFromPoint(%f, %f).innerText`, finger.X, finger.Y)
	assertStill := func(when string) {
		t.Helper()
		if top := eval[float64](p.browserPage, row); math.Abs(top-rowTop) > 1 {
			t.Errorf("%s the row went from %.0f to %.0f px", when, rowTop, top)
		}
	}

	p.press(finger)
	p.waitFor(fmt.Sprintf(`document.querySelector('%s').innerText !== "Supprimer"`, button))
	if after := p.scrollTop(); after != before {
		t.Errorf("the first tap on Supprimer scrolled the list from %.0f to %.0f px", before, after)
	}
	if text := eval[string](p.browserPage, underFinger); text != "Supprimer\u00a0?" {
		t.Fatalf("under the finger: %q, want Supprimer ?", text)
	}
	p.waitFor(fmt.Sprintf(`document.querySelector('%s').innerText === "Supprimer"`, button))
	assertStill("once Supprimer ? was over")

	laptop.Start(server.NewLocalNetworkRouter(deps), deps.Log)
	p.run(`dispatchEvent(new Event("online"))`)
	p.waitFor(allSent)
	p.waitFor(noUnreachableLine)
	if flagged := eval[int](p.browserPage, `document.querySelectorAll(".item .flag").length`); flagged < 8 {
		t.Errorf("%d rows flagged, want the reply to have made the rows above taller", flagged)
	}
	if text := eval[string](p.browserPage, underFinger); text != "Supprimer" {
		t.Errorf("once everything was sent, under the finger: %q, want Supprimer", text)
	}

	laptop.Stop()
	finger, rowTop = p.centre(button), eval[float64](p.browserPage, row)
	p.press(finger)
	p.press(finger)
	p.waitFor(notSent(1))
	p.waitFor(unreachableLine)
	assertStill("once the deletion was waiting to be sent")

	p.tab("finish")
	if top := p.scrollTop(); top != 0 {
		t.Errorf("another screen opens scrolled by %.0f px", top)
	}
	p.tab("list")
	if top := p.scrollTop(); top != 0 {
		t.Errorf("Ma liste opens again scrolled by %.0f px", top)
	}
}

func TestTheReasonToConfirmAnywayIsReadWithoutScrolling(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	addTeam(t, deps, 5, "r1", "Maximilienne de La Rochefoucauld", "Anne-Charlotte Vandenbroucke")
	p, laptop := newSmallPhone(t, deps)
	p.recordFinish("5")
	p.tab("count")
	for range 2 {
		p.keys("3")
		p.click(`[data-act=count_next]`)
		p.keys("100")
		p.click(`[data-act=confirm_count]`)
	}

	assertReason := func(situation, want string) {
		t.Helper()
		if label := p.text(".confirm"); label != "Valider quand même" {
			t.Errorf("%s: confirm key %q", situation, label)
		}
		got := eval[struct {
			Text                     string
			Scrolled, Lines          float64
			Cut, Covered, OverKeypad bool
		}](p.browserPage, `(() => {
			const reason = document.querySelector(".team .reason");
			if (!reason) return {Text: "none, but " + document.querySelector(".team").innerText};
			const box = reason.getBoundingClientRect();
			const text = document.createRange();
			text.selectNodeContents(reason);
			const onScreen = [box.top + 1, box.bottom - 1].every(y => document.elementFromPoint(180, y) === reason);
			return {
				Text: reason.innerText, Scrolled: document.querySelector(".main").scrollTop,
				Lines: text.getClientRects().length, Cut: reason.scrollWidth > reason.clientWidth, Covered: !onScreen,
				OverKeypad: box.bottom > document.querySelector(".keypad").getBoundingClientRect().top,
			};
		})()`)
		if got.Text != want || got.Scrolled != 0 || got.Lines != 1 || got.Cut || got.Covered || got.OverKeypad {
			t.Errorf("%s: reason %+v, want %q whole on one line", situation, got, want)
		}
	}
	const unknown, finished = "Numéro absent de la liste", "Arrivée déjà enregistrée"
	onBothScreens := func(line string) {
		t.Helper()
		p.openPad()
		p.keys("1234")
		assertReason("finish, unknown number"+line, unknown)
		p.keys("<<<<5")
		assertReason("finish, already finished"+line, finished)
		p.click(`[data-act=delete_waiting]`)
		p.click(`[data-act=delete_waiting]`)

		p.tab("count")
		for _, count := range []struct{ situation, number, reason string }{
			{"unknown number", "1234", unknown},
			{"already finished, before the time limit", "5", finished},
			{"already counted, before the time limit", "3", "Équipe déjà comptée"},
			{"round not started", "4", "Manche pas encore démarrée"},
			{"before the time limit", "1", "Temps limite pas encore atteint"},
		} {
			p.click(`[data-act=count_field][data-field=number]`)
			p.keys("<<<<" + count.number)
			p.click(`[data-act=count_next]`)
			p.keys("<<<<<100")
			assertReason("count, "+count.situation+line, count.reason)
		}
		p.click(`[data-act=count_field][data-field=number]`)
		p.keys("<<<<")
		p.click(`[data-act=count_field][data-field=pieces]`)
		p.keys("<<<<<")
		p.click(`[data-act=count_field][data-field=number]`)
	}
	onBothScreens("")
	p.queueOffline(laptop, "2")
	onBothScreens(", laptop unreachable")
}

type keyBox struct {
	Key                      string
	Left, Top, Width, Height float64
}

func (p phone) keyBoxes() []keyBox {
	p.t.Helper()
	return eval[[]keyBox](p.browserPage, `[...document.querySelectorAll(".keypad button")].map(key => {
		const box = key.getBoundingClientRect();
		return {Key: key.dataset.key ?? "confirm", Left: box.left, Top: box.top, Width: box.width, Height: box.height};
	})`)
}

func TestTheJudgesKeysKeepTheirPlaceAndSize(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p, laptop := newSmallPhone(t, deps)
	var want []keyBox
	assertStill := func(when, label string) {
		t.Helper()
		if got := p.text(".confirm"); got != label {
			t.Errorf("%s: confirm key %q, want %q", when, got, label)
		}
		for i, got := range p.keyBoxes() {
			if got != want[i] {
				t.Errorf("%s: key %+v, was %+v", when, got, want[i])
				break
			}
		}
		overflowing := eval[bool](p.browserPage, `(() => {
			const key = document.querySelector(".confirm");
			const text = document.createRange();
			text.selectNodeContents(key);
			const [inner, outer] = [text.getBoundingClientRect(), key.getBoundingClientRect()];
			return inner.left < outer.left || inner.right > outer.right || inner.top < outer.top || inner.bottom > outer.bottom;
		})()`)
		if overflowing {
			t.Errorf("%s: %q overflows the confirm key", when, label)
		}
		if under := eval[bool](p.browserPage, `document.querySelector(".confirm").getBoundingClientRect().bottom >
			document.querySelector(".issues, .tabs").getBoundingClientRect().top`); under {
			t.Errorf("%s: the confirm key is under what is below the page", when)
		}
	}

	p.tab("count")
	want = p.keyBoxes()
	for _, key := range want {
		if key.Height < 44 || key.Height > 45 {
			t.Errorf("key %+v, want 44 px high", key)
		}
	}
	assertStill("count, both fields empty", "Suivant")
	p.click(`[data-act=count_field][data-field=pieces]`)
	assertStill("count, on the empty pieces", "Valider")
	p.keys("100")
	assertStill("count, only the pieces typed", "Valider")
	p.click(`[data-act=count_field][data-field=number]`)
	p.keys("1")
	assertStill("count, both fields typed", "Suivant")
	p.click(`[data-act=count_next]`)
	assertStill("count, before the time limit", "Valider quand même")
	p.queueOffline(laptop, "2")
	p.tab("count")
	assertStill("count, laptop unreachable", "Valider quand même")
	p.keys("<<<")
	assertStill("count, laptop unreachable, pieces erased", "Valider quand même")

	laptop.Start(server.NewLocalNetworkRouter(deps), deps.Log)
	p.click(`.top [data-act=send]`)
	p.waitFor(noUnreachableLine)
	p.openPad()
	want = p.keyBoxes()
	assertStill("finish, nothing typed", "Valider")
	p.keys("1")
	assertStill("finish, a team's number", "Valider")
	p.keys("234")
	assertStill("finish, an unknown number", "Valider quand même")
	p.click(`[data-act="nav"][data-screen="back"]`)
	p.tab("list")
	p.click(`[data-act=fix]`)
	assertStill("fix, the recorded number", "Enregistrer")
	p.keys("<1234")
	assertStill("fix, an unknown number", "Enregistrer")
	p.queueOffline(laptop, "3")
	p.openPad()
	assertStill("finish, laptop unreachable", "Valider")
	p.keys("1234")
	assertStill("finish, laptop unreachable, an unknown number", "Valider quand même")
	p.tab("list")
	p.click(`[data-act=fix]`)
	assertStill("fix, laptop unreachable", "Enregistrer")
}

func TestTheJudgesClockShowsWholeWithSomethingNotSent(t *testing.T) {
	deps := newDeps(t)
	judgePageContest(t, deps)
	p, laptop := newSmallPhone(t, deps)
	const headerHeight = `document.querySelector(".top").getBoundingClientRect().height`
	want := eval[float64](p.browserPage, headerHeight)
	assertHeader := func() {
		t.Helper()
		status := p.text(".top .pill")
		if height := eval[float64](p.browserPage, headerHeight); height != want {
			t.Errorf("%q: header %.1f px high, want %.1f", status, height, want)
		}
		if room := eval[float64](p.browserPage, `(() => {
			const clock = document.createRange();
			clock.selectNodeContents(document.querySelector(".clock"));
			return document.querySelector(".top .pill").getBoundingClientRect().left - clock.getBoundingClientRect().right;
		})()`); room < 0 {
			t.Errorf("%q covers %.0f px of the clock", status, -room)
		}
		p.fitsPhone("header with " + status)
	}
	assertHeader()
	p.queueOffline(laptop, "1")
	p.waitFor(notSent(1))
	assertHeader()
	for n := 2; n <= 10; n++ {
		p.recordFinish("2")
		p.waitFor(notSent(n))
		if n == 2 || n == 10 {
			assertHeader()
		}
	}
}
