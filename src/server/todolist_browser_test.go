package server_test

import (
	"strings"
	"testing"

	"github.com/chromedp/chromedp"

	"github.com/mofleury/puzzle-contest-timer/internal/apptest"
	"github.com/mofleury/puzzle-contest-timer/server"
)

// TestToDoListRulesInTheBrowser imports the to-do list's module alone: a line's element is a text naming the list it
// comes from.
func TestToDoListRulesInTheBrowser(t *testing.T) {
	deps := newDeps(t)
	p := openPage(t, 1024, 768)
	p.do(chromedp.Navigate(apptest.Serve(t, server.NewLocalhostRouter(deps), deps) + "/static/style.css"))
	failures := eval[[]string](p, `(async () => {
		const ToDo = await import("/static/todolist.js");
		const failures = [];
		const check = (what, got, want) => {
			if (JSON.stringify(got) !== JSON.stringify(want)) failures.push(what + ": got " + JSON.stringify(got) + ", want " + JSON.stringify(want));
		};
		const run = (s, ...events) => events.reduce(ToDo.reduce, s);
		const flag = (id, request, round = "r1") => ({id, round, element: id + "@" + request, lines: []});
		const group = (request, ...teams) => ({id: "g", round: "r1", element: "g@" + request, text: teams.length + " teams",
			lines: teams.map((id) => ({id, element: id + "@" + request, lines: []}))});
		const list = (request, ...lines) => ({request, lines: lines.map((line) => typeof line === "string" ? flag(line, request) : line)});
		const start = (...lines) => ToDo.initial(list(0, ...lines).lines);
		const refreshed = (...args) => ({type: "refreshed", list: list(...args)});
		const toggled = (id) => ({type: "toggled", id});
		const sent = (id) => ({type: "decision_sent", id});
		const decided = (id, list) => ({type: "decided", id, done: "done", stillFlagged: "done, still flagged", undo: "undo", list});
		const elements = (s) => s.lines.map((line) => line.element);
		const shown = (s) => s.lines.filter((line) => ToDo.isShown(s, line)).map((line) => line.id);
		const state = (s, id) => { const {element, open, decided, message, undo} = ToDo.find(s.lines, id); return [element, open, decided, message, undo]; };

		check("lines not touched are taken afresh, in the order fetched", elements(run(start("a", "b", "c"), refreshed(1, "c", "n", "a"))), ["c@1", "n@1", "a@1"]);
		check("an open line stays as it is", elements(run(start("a", "b"), toggled("a"), refreshed(1, "a", "b"))), ["a@0", "b@1"]);
		check("an open line no longer to do stays after the line it followed",
			elements(run(start("a", "b", "c"), toggled("b"), refreshed(1, "a", "n", "c"))), ["a@1", "b@0", "n@1", "c@1"]);
		check("so does the first one, first", elements(run(start("a", "b"), toggled("a"), refreshed(1, "n", "b"))), ["a@0", "n@1", "b@1"]);
		check("lines that stay follow one another", elements(run(start("a", "b", "c"), toggled("b"), toggled("c"), refreshed(1, "a", "n"))), ["a@1", "b@0", "c@0", "n@1"]);
		check("a line closed again leaves at the next list", elements(run(start("a", "b"), toggled("a"), toggled("a"), refreshed(1, "b"))), ["b@1"]);

		let s = run(start("a", "b"), refreshed(2, "a", "b"), refreshed(1, "old"));
		check("a list asked for earlier and answered later is ignored", elements(s), ["a@2", "b@2"]);

		s = run(start("a", "b"), toggled("a"), sent("a"), decided("a", list(1, "b")));
		check("a flag gone from the list is decided, with Undo", state(s, "a"), ["a@0", false, true, "done", "undo"]);
		check("a decided line stays in its place", elements(run(s, refreshed(2, "n", "b"))), ["a@0", "n@2", "b@2"]);
		check("a decided line is closed: the address does not open it", state(run(s, {type: "address_opened", id: "a"}), "a")[1], false);
		check("without a list after the decision, the flag is decided", state(run(start("a"), toggled("a"), decided("a", null)), "a"), ["a@0", false, true, "done", "undo"]);
		s = run(start("a"), toggled("a"), refreshed(3), decided("a", list(2, "a")));
		check("a later list already here tells whether the flag is left", state(s, "a").slice(1, 3), [false, true]);

		s = run(start("a", "b"), toggled("b"), sent("b"), decided("b", list(1, "b", "a")));
		check("a flag left open is taken afresh, open, with what was done", state(s, "b"), ["b@1", true, false, "done, still flagged", "undo"]);
		check("and stays in its place", elements(s), ["a@1", "b@1"]);
		s = run(s, toggled("b"), refreshed(2, "b", "a"));
		check("closed, it still says what was done, in its place", [state(s, "b"), elements(s)], [["b@2", false, false, "done, still flagged", "undo"], ["a@2", "b@2"]]);
		check("it says it again when its flag comes back", state(run(s, refreshed(3, "a"), refreshed(4, "a", "b")), "b")[3], "done, still flagged");
		let failed = run(s, {type: "undo_failed", id: "b", error: "not saved"});
		check("a failed Undo says so and is offered again", state(failed, "b").slice(3), ["not saved", "undo"]);
		check("until the next list", state(run(failed, refreshed(3, "a", "b")), "b")[3], "done, still flagged");
		check("undone, it says nothing", state(run(s, {type: "undone", id: "b", list: list(3, "a", "b")}, refreshed(4, "a", "b")), "b"), ["b@4", false, false, null, null]);
		check("refused as stale, it no longer says what was done", state(run(s, toggled("b"), {type: "stale", id: "b", error: "changed since", list: list(3, "a", "b")}), "b"), ["b@3", true, false, null, null]);
		check("decided at last, it says so", state(run(s, toggled("b"), decided("b", list(3, "a"))), "b").slice(2), [true, "done", "undo"]);

		s = run(start("a", "b"), toggled("b"), sent("b"), decided("b", list(1, "a")));
		check("undone, a line is as in the list fetched, closed, in its place", [state(run(s, {type: "undone", id: "b", list: list(2, "b", "a")}), "b"), elements(run(s, {type: "undone", id: "b", list: list(2, "b", "a")}))],
			[["b@2", false, false, null, null], ["a@2", "b@2"]]);
		check("undone without a list, it is still there", state(run(s, {type: "undone", id: "b", list: null}), "b"), ["b@0", false, false, null, null]);

		const stale = (id, list) => ({type: "stale", id, error: "changed since", list});
		check("refused as stale, a line is taken afresh, open", state(run(start("a"), toggled("a"), sent("a"), stale("a", list(1, "a"))), "a"), ["a@1", true, false, null, null]);
		check("so is one whose Undo is refused", state(run(s, stale("b", list(2, "a", "b"))), "b"), ["b@2", true, false, null, null]);
		check("one settled meanwhile is decided with the reason, without Undo", state(run(start("a"), toggled("a"), sent("a"), stale("a", list(1))), "a"), ["a@0", false, true, "changed since", null]);

		const teams = start("a", group(0, "t1", "t2", "t3"));
		const form = (id, form) => ({type: "form_toggled", id, form});
		s = run(teams, toggled("g"), form("t2", "count"));
		check("a team's form opens", state(s, "t2")[1], "count");
		check("its other form takes its place", state(run(s, form("t2", "finish")), "t2")[1], "finish");
		check("asked again, it closes", state(run(s, form("t2", "count")), "t2")[1], false);
		s = run(s, decided("t2", null), refreshed(1, "a", group(1, "t1", "t3")));
		check("an open group stays, with the new count", [ToDo.find(s.lines, "g").element, ToDo.find(s.lines, "g").text], ["g@0", "2 teams"]);
		check("a team decided stays in its place in the group", ToDo.find(s.lines, "g").lines.map((line) => line.element), ["t1@1", "t2@0", "t3@1"]);
		s = run(s, toggled("g"), refreshed(2, "a"));
		check("a closed group no longer to do stays while a team in it is decided", [elements(s), ToDo.find(s.lines, "g").lines.map((line) => line.id)], [["a@2", "g@0"], ["t2"]]);
		check("a team undone is as before", state(run(s, {type: "undone", id: "t2", list: null}), "t2"), ["t2@0", false, false, null, null]);

		const filtered = (filter) => ({type: "filter_chosen", filter});
		s = run(start("a", flag("b", 0, "r2")), filtered("r1"));
		check("a filter shows its round's lines", shown(s), ["a"]);
		check("and holds through a new list", shown(run(s, refreshed(1, "a", "n", flag("b", 1, "r2")))), ["a", "n"]);
		s = run(s, toggled("a"), sent("a"), decided("a", {request: 1, lines: [flag("a", 1, "none"), flag("b", 1, "r2")]}));
		check("a flag moved to another round is still shown under the filter it was decided under", shown(s), ["a"]);
		check("and under its new round", shown(run(s, filtered("none"))), ["a"]);
		check("but not under others", shown(run(s, filtered("r2"))), ["b"]);
		s = run(s, {type: "address_opened", id: "b"});
		check("the address opens its line and shows every round", [s.filter, state(s, "b")[1]], ["all", true]);
		check("an address of no line changes nothing", run(s, filtered("r2"), {type: "address_opened", id: "ranking-r1"}).filter, "r2");
		return failures;
	})()`)
	if len(failures) > 0 {
		t.Errorf("to-do list rules:\n%s", strings.Join(failures, "\n"))
	}
}
