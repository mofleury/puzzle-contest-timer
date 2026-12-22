package server_test

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

func (p browserPage) choosePaper(code string) {
	p.t.Helper()
	p.run(fmt.Sprintf(`(() => { const s = document.getElementById("badge-paper"); s.value = %q; s.dispatchEvent(new Event("change")); })()`, code))
}

func (p browserPage) startAtLabel(label int) {
	p.t.Helper()
	p.run(fmt.Sprintf(`(() => { const f = document.getElementById("badge-first"); f.value = %d; f.dispatchEvent(new Event("input")); })()`, label))
}

// assertOnlySheetsPrint checks the page as printed on A4 (794 pixels wide): anything wider makes Chrome shrink it all.
func (p browserPage) assertOnlySheetsPrint() {
	p.t.Helper()
	p.do(chromedp.EmulateViewport(794, 1123), printMedia("print"))
	if got := eval[string](p, `(() => {
		const sheet = document.querySelector(".badge-sheet").getBoundingClientRect();
		const others = [...document.body.querySelectorAll("*")].filter(e => !e.closest(".badge-sheets") && !e.querySelector(".badge-sheets") && e.getBoundingClientRect().height > 0);
		return [Math.round(sheet.left), Math.round(sheet.top), document.documentElement.scrollWidth, ...others.map(e => e.className || e.tagName)].join(" ");
	})()`); got != "0 0 794" {
		p.t.Errorf("printed sheet's left, top, page width and other parts: %s, want 0 0 794", got)
	}
	p.do(printMedia(""), chromedp.EmulateViewport(1024, 800))
}

func printMedia(media string) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Media: media})
		return err
	})
}

const badgeCorners = `[...document.querySelectorAll(".badge")].map(b => {
	const page = b.parentElement.getBoundingClientRect(), box = b.getBoundingClientRect(), mm = 210 / page.width;
	return [(box.left - page.left) * mm, (box.top - page.top) * mm].map(v => v.toFixed(1)).join(",");
})`

func (p browserPage) printedPages() int {
	p.t.Helper()
	yes := true
	var pdf []byte
	p.do(chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		result, err := cdp.Call(ctx, target, page.PrintToPDF, page.PrintToPDFParams{PreferCSSPageSize: &yes, PrintBackground: &yes})
		pdf = result.Data
		return err
	}))
	return len(regexp.MustCompile(`/Type\s*/Page\b`).FindAll(pdf, -1))
}

func TestBrowserPrintsTheBadgesOnTheLabelsOfTheSheetChosen(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	for number := 101; number <= 122; number++ {
		addTeam(t, deps, number, "r1", fmt.Sprintf("Anne-Charlotte Montgomery-Featherstonehaugh %d", number),
			fmt.Sprintf("Maximilien de Montmorency-Laval %d", number))
	}
	p, base := setupBrowser(t, deps)
	p.do(chromedp.Navigate(base+"/setup/badges"), chromedp.WaitVisible(".badge-sheet"))
	if got := p.printedPages(); got != 3 {
		t.Errorf("%d pages of plain paper, want 3", got)
	}
	if !eval[bool](p, `document.getElementById("badge-lines").checked && document.getElementById("badge-first").offsetParent === null`) {
		t.Error("plain paper starts without cutting lines or asks for a first label")
	}

	p.choosePaper("3652")
	if eval[bool](p, `document.getElementById("badge-lines").checked || document.getElementById("badge-labels-hint").hidden`) {
		t.Error("a label sheet starts with cutting lines or without its hint")
	}
	corners := eval[[]string](p, badgeCorners)
	if want := []string{"0.0,0.4", "70.0,0.4", "140.0,0.4", "0.0,42.7"}; !slices.Equal(corners[:4], want) {
		t.Errorf("labels at %v, want %v", corners[:4], want)
	}
	p.assertOnlySheetsPrint()
	if got := p.printedPages(); got != 2 {
		t.Errorf("%d pages of 3652, want 2", got)
	}
	if spilled := eval[int](p, `[...document.querySelectorAll(".badge")].filter(b => b.scrollHeight > b.clientHeight || b.scrollWidth > b.clientWidth).length`); spilled != 0 {
		t.Errorf("%d badges spill out of their label", spilled)
	}

	p.startAtLabel(21)
	p.waitFor(`document.querySelector(".badge-sheet").querySelectorAll(".badge").length === 1`)
	if got := eval[[]string](p, badgeCorners)[0]; got != "140.0,254.2" && got != "140.0,254.3" {
		t.Errorf("first badge at %s, want the last label", got)
	}

	p.choosePaper("L4784 – L4787")
	if got, want := eval[[]string](p, badgeCorners)[:3], []string{"17.5,13.5", "112.5,13.5", "17.5,68.5"}; !slices.Equal(got, want) {
		t.Errorf("name badge labels at %v, want %v", got, want)
	}

	p.choosePaper("3652")
	p.click("#badge-lines")
	p.do(chromedp.Reload(), chromedp.WaitVisible(".badge-sheet"))
	p.waitFor(`document.getElementById("badge-paper").value === "3652" && document.getElementById("badge-lines").checked && document.getElementById("badge-first").value === "1" && document.querySelector(".badge-cutting-lines") !== null`)
}

func TestBrowserPrintsOneTeamsBadgeAloneOnTheLabelAsked(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	for number := 101; number <= 160; number++ {
		addTeam(t, deps, number, "r1", fmt.Sprintf("Player %d", number))
	}
	p, base := setupBrowser(t, deps)
	p.do(chromedp.Navigate(base+"/setup/teams?team=103"), chromedp.WaitVisible(".badge-options summary"))
	p.click(".badge-options summary")
	p.choosePaper("3652")
	p.startAtLabel(5)
	p.run(`window.print = () => {}`)
	p.click("[data-print-badge]")
	if got := eval[[]string](p, `[...document.querySelectorAll(".badge-sheet > *")].map(cell => cell.innerText || cell.textContent.trim().split(/\s+/)[0] || "-")`); len(got) != 5 || got[3] != "-" {
		t.Errorf("cells %q, want the badge fifth", got)
	}
	p.assertOnlySheetsPrint()
	if got := p.printedPages(); got != 1 {
		t.Errorf("%d pages, want 1", got)
	}
	p.run(`dispatchEvent(new Event("afterprint"))`)
	if !eval[bool](p, `!document.body.classList.contains("print-one") && document.querySelector("main #badge-sheets") !== null`) {
		t.Error("the team page is not back after printing")
	}
}

func addNamedTeam(t *testing.T, deps server.Deps, number int, name string, members ...string) {
	t.Helper()
	addTeam(t, deps, number, "r1", members...)
	change := func(setup contest.Setup) (contest.Setup, error) {
		setup = setup.Clone()
		i := slices.IndexFunc(setup.Teams, func(team contest.TeamSetup) bool { return team.Number == number })
		setup.Teams[i].Name = name
		return setup, nil
	}
	if _, err := deps.Contests.Current().ChangeSetup(change); err != nil {
		t.Fatal(err)
	}
}

const badgeTexts = `[...document.querySelectorAll(".badge")].map(b => [...b.querySelectorAll("p")].map(p =>
	p.children.length ? [...p.children].map(c => c.textContent).join(" + ") : p.textContent.trim()).join(" | "))`

// badgeLayoutProblems lists, for each badge, text outside its margins, sizes in the wrong order and cuts without "…". Chrome lets the "…" of a
// clamped text overhang by a pixel.
const badgeLayoutProblems = `[...document.querySelectorAll(".badge")].flatMap(b => {
	const problems = [], number = b.querySelector(".badge-number"), box = b.getBoundingClientRect(), style = getComputedStyle(b);
	const zoom = box.width / b.offsetWidth, size = e => parseFloat(getComputedStyle(e).fontSize);
	const report = text => problems.push(number.textContent + ": " + text);
	for (const e of b.querySelectorAll("p, span")) {
		const r = e.getBoundingClientRect(), slack = 0.5;
		if (r.top < box.top + parseFloat(style.paddingTop) * zoom - slack || r.bottom > box.bottom - parseFloat(style.paddingBottom) * zoom + slack ||
			r.left < box.left + parseFloat(style.paddingLeft) * zoom - slack || r.right > box.right - parseFloat(style.paddingRight) * zoom + slack) report(e.className + " in the margin: " + e.textContent.trim());
		if (e !== number && size(e) >= size(number)) report(e.className + " as large as the number");
		if (e.scrollWidth > e.clientWidth + 1 && getComputedStyle(e).textOverflow !== "ellipsis") report(e.className + " cut without an ellipsis");
	}
	const participants = b.querySelector(".badge-participants");
	if (participants && size(participants) >= size(b.querySelector(".badge-names"))) report("participants as large as the team name");
	return problems;
})`

func TestBrowserBadgesShowTheTeamNameAndItsParticipantsWithinTheLabel(t *testing.T) {
	deps := newDeps(t)
	setupContest(t, deps)
	long := []string{"Anne-Charlotte Montgomery-Featherstonehaugh", "Maximilien de Montmorency-Laval",
		"Wilhelmina Throckmorton-Weatherington", "Bartholomew Oluwaseun Wolfeschlegelstein"}
	longTeam := "The Most Extraordinarily Meticulous Jigsaw Puzzle Assembly Society of Greater Lausanne and Surroundings"
	addTeam(t, deps, 101, "r1", "Anna Martin")
	addNamedTeam(t, deps, 102, "Lone Wolf", "Bruno Keller")
	addNamedTeam(t, deps, 103, "chloé dubois", "Chloé Dubois")
	addNamedTeam(t, deps, 104, "Edge First", "Emma Weber", "Luc Favre")
	addNamedTeam(t, deps, 105, "The Corner Pieces", long...)
	addNamedTeam(t, deps, 106, longTeam, "Paul Rey", "Nina Roth", "Hugo Blanc")
	addNamedTeam(t, deps, 107, longTeam+" 2", long[0]+" II", long[1]+" II", long[2]+" II", long[3]+" II")
	addNamedTeam(t, deps, 108, "Big Table", long[0]+" III", long[1]+" III", long[2]+" III", long[3]+" III", "Zoé Zimmermann-Vuilleumier", "Yves Yersin")
	p, base := setupBrowser(t, deps)
	p.do(chromedp.Navigate(base+"/setup/badges"), chromedp.WaitVisible(".badge-sheet"))
	texts := eval[[]string](p, badgeTexts)
	want := []string{
		"101 | Anna Martin | Solo",
		"102 | Lone Wolf | Bruno Keller | Solo",
		"103 | Chloé Dubois | Solo",
		"104 | Edge First | Emma Weber + Luc Favre | Solo",
		"105 | The Corner Pieces | " + strings.Join(long, " + ") + " | Solo",
	}
	if len(texts) != 8 || !slices.Equal(texts[:5], want) {
		t.Errorf("badges\n got %q\nwant %q", texts, want)
	}
	p.do(chromedp.EmulateViewport(794, 1123), printMedia("print"))
	for _, paper := range eval[[]string](p, `[...document.getElementById("badge-paper").options].map(o => o.value)`) {
		p.choosePaper(paper)
		if problems := eval[[]string](p, badgeLayoutProblems); len(problems) != 0 {
			t.Errorf("%s: %q", paper, problems)
		}
	}

	p.do(printMedia(""), chromedp.Navigate(base+"/setup/teams?team=105"), chromedp.WaitVisible(".badge-options summary"))
	if got := eval[[]string](p, badgeTexts); !slices.Equal(got, want[4:]) {
		t.Errorf("the team's own badge %q, want %q", got, want[4:])
	}
}
