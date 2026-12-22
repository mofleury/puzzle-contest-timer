package server_test

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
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
