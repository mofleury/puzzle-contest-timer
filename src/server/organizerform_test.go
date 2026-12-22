package server_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/server"
	"github.com/mofleury/puzzle-contest-timer/web"
)

const otherContestOpened = "Nothing was changed: another contest was opened in the meantime."

// postedForm is a form of a page as the browser would post it untouched.
type postedForm struct {
	action string
	fields url.Values
}

var (
	postForm    = regexp.MustCompile(`(?s)<form([^>]*method="post"[^>]*)>(.*?)</form>`)
	formAction  = regexp.MustCompile(`\saction="([^"]*)"`)
	hiddenField = regexp.MustCompile(`<input type="hidden" name="([^"]*)" value="([^"]*)"`)
	buttonURL   = regexp.MustCompile(`formaction="([^"]*)"`)
)

func postForms(page string) []postedForm {
	var forms []postedForm
	for _, match := range postForm.FindAllStringSubmatch(page, -1) {
		fields := url.Values{}
		for _, field := range hiddenField.FindAllStringSubmatch(match[2], -1) {
			fields.Add(field[1], strings.ReplaceAll(field[2], "&amp;", "&"))
		}
		forms = append(forms, postedForm{formAction.FindStringSubmatch(match[1])[1], fields})
		for _, button := range buttonURL.FindAllStringSubmatch(match[2], -1) {
			forms = append(forms, postedForm{button[1], fields})
		}
	}
	return forms
}

func formOf(t *testing.T, page, action string) postedForm {
	t.Helper()
	forms := postForms(page)
	i := slices.IndexFunc(forms, func(form postedForm) bool { return form.action == action })
	if i < 0 {
		t.Fatalf("no form posts to %s", action)
	}
	return forms[i]
}

func openAnother(t *testing.T, deps server.Deps) {
	t.Helper()
	if err := deps.Contests.Switch(otherContest(t, deps, "Other")); err != nil {
		t.Fatal(err)
	}
}

func TestTheSwitchNoticeShowsOnceEvenAfterAFormIsSent(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	created := post(t, router, "/contests/create", url.Values{"name": {"Practice"}})
	form := formOf(t, get(t, router, created.Header().Get("Location")).Body.String(), "/setup/rounds")
	form.fields.Set("name", "Solo")
	form.fields.Set("piece_total", "500")
	form.fields.Set("time_limit_minutes", "90")

	assertRedirect(t, post(t, router, form.action, form.fields), "/setup?undo=1")
}

func TestAPageOfTheContestOpenBeforeChangesNothingInTheOneOpenNow(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	setupContest(t, deps)
	form := formOf(t, get(t, router, "/setup").Body.String(), "/setup/rounds/r1/delete")
	openAnother(t, deps)
	setupContest(t, deps)

	assertRefused(t, router, post(t, router, form.action, form.fields), otherContestOpened)
	if rounds := deps.Contests.Current().Setup().Rounds; len(rounds) != 2 {
		t.Errorf("rounds of the contest open now: %+v", rounds)
	}
}

// contestPages are pages holding, together, every form that acts on the open contest.
func contestPages(t *testing.T, deps server.Deps, router http.Handler) []string {
	t.Helper()
	start := liveContest(t, deps)
	addTeam(t, deps, 5, "r1", "Marie", "Jean")
	addParticipant(t, deps, "Newcomer")
	record(t, deps,
		contest.JudgeSignedIn{JudgeID: "j1", Name: "Léa", TokenHash: "h1"},
		contest.FinishRecorded{FinishID: "f1", Number: 1, TapTime: start.Add(100 * time.Minute), Judge: "j1"},
		contest.FinishRecorded{FinishID: "f2", Number: 77, TapTime: start.Add(20 * time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "c1", Number: 2, Pieces: 100, Mode: "placed", CountedAt: start.Add(91 * time.Minute), Judge: "j1"},
		contest.CountRecorded{ID: "c2", Number: 2, Pieces: 120, Mode: "placed", CountedAt: start.Add(92 * time.Minute), Judge: "j1"},
	)
	saved := post(t, router, "/setup/contest", url.Values{"name": {"Puzzle day"}})
	paths := []string{
		"/", "/rounds/todo", "/judges", "/judges/part/table", "/log?number=1", "/log?number=2", "/log?number=3",
		saved.Header().Get("Location"), "/setup/teams?team=1", "/setup/teams?team=new", "/setup/import",
		"/setup/participants?p=" + participantID(t, deps, "Newcomer"),
	}
	var pages []string
	for _, path := range paths {
		res := get(t, router, path)
		if res.Code != http.StatusOK {
			t.Fatalf("GET %s answered %d", path, res.Code)
		}
		pages = append(pages, res.Body.String())
	}
	return append(pages,
		postCSV(t, router, get(t, router, "/setup/export.csv").Body.String()+"Duo;;Max\r\n").Body.String(),
		postRoundsCSV(t, router, "round,pieces,time limit (minutes)\nSolo,500,90\nDuo,1000,120\nTrio,300,60\n").Body.String(),
		post(t, router, "/setup/teams", url.Values{"round_id": {"r1"}, "number": {"9"}}).Body.String(),
	)
}

// contestFormAddresses are the addresses these forms are sent to, as patterns.
var contestFormAddresses = []string{
	"/add/count", "/add/finish", "/judges/*/sign-out", "/judges/pin",
	"/reports/*/accept", "/reports/*/correct-number", "/reports/*/correct-time", "/reports/*/discard",
	"/rounds/*/start-correction", "/rounds/start",
	"/setup/contest", "/setup/import", "/setup/import-rounds", "/setup/import-rounds/confirm", "/setup/import/confirm",
	"/setup/participants", "/setup/participants/*", "/setup/participants/*/delete",
	"/setup/rounds", "/setup/rounds/*", "/setup/rounds/*/delete",
	"/setup/teams", "/setup/teams/*/delete", "/setup/undo",
}

var formItem = regexp.MustCompile(`^(/(?:reports|judges|rounds|setup/participants|setup/rounds|setup/teams)/)(?:[^/]*[0-9][^/]*|[a-z0-9]{8,})(/|$)`)

func isAboutTheApp(address string) bool { return strings.HasPrefix(address, "/judges/tunnel") }

func TestEveryFormAboutTheOpenContestNamesIt(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	pages := contestPages(t, deps, router)
	id := deps.Contests.Current().State().ContestID
	seen := map[string]bool{}
	for _, page := range pages {
		for _, form := range postForms(page) {
			if isAboutTheApp(form.action) {
				continue
			}
			seen[formItem.ReplaceAllString(form.action, "$1*$2")] = true
			if got := form.fields["contest"]; !slices.Equal(got, []string{id}) {
				t.Errorf("the form to %s names the contest %q, want %q", form.action, got, id)
			}
		}
	}
	if got := slices.Sorted(maps.Keys(seen)); !slices.Equal(got, contestFormAddresses) {
		t.Errorf("forms seen\n got %q\nwant %q", got, contestFormAddresses)
	}

	_, answer := fetch(t, router, "/reports/f1/accept", url.Values{"version": {"f1"}})
	if answer.Undo == nil || answer.Undo.Fields["contest"] != id {
		t.Errorf("the Undo of a decision does not name the contest: %+v", answer.Undo)
	}
}

func TestAFormNamingNoContestOrAnotherChangesNothing(t *testing.T) {
	deps := newDeps(t)
	router := server.NewLocalhostRouter(deps)
	contestPages(t, deps, router)
	store := deps.Contests.Current()
	setup, events := store.Setup(), len(store.Events())
	for _, address := range contestFormAddresses {
		path := strings.Replace(address, "*", "1", 1)
		for _, form := range []url.Values{{}, {"contest": {"another"}}} {
			assertRefused(t, router, postAsSent(t, router, path, form), otherContestOpened)
		}
		if res := postAsSent(t, router, path+"?contest="+store.State().ContestID, url.Values{}); !strings.Contains(res.Header().Get("Location"), "error=other_contest") {
			t.Errorf("%s takes the contest from its address", path)
		}
	}
	if len(store.Events()) != events || !slices.EqualFunc(store.Setup().Teams, setup.Teams, func(a, b contest.TeamSetup) bool { return a.Number == b.Number }) ||
		!slices.Equal(store.Setup().Rounds, setup.Rounds) || !slices.Equal(store.Setup().Participants, setup.Participants) {
		t.Error("a refused form changed the contest")
	}
}

func TestADecisionOfAnotherContestIsRefusedBesideItsLine(t *testing.T) {
	deps := newDeps(t)
	liveContest(t, deps)
	code, answer := fetch(t, server.NewLocalhostRouter(deps), "/add/finish", url.Values{"contest": {"another"}, "number": {"3"}, "time": {"10:00"}})
	if code != http.StatusUnprocessableEntity || answer.Error != otherContestOpened || answer.Stale {
		t.Errorf("answered %d %+v", code, answer)
	}
}

func TestARefusalKeepsThePagesOwnSettings(t *testing.T) {
	deps := newDeps(t)
	liveContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	res := post(t, router, "/setup/teams/1/delete", url.Values{"back": {"/setup/teams?number=7&team=1"}})
	assertRedirect(t, res, "/setup/teams?e_number=1&error=team_locked&number=7&team=1")
	assertPage(t, get(t, router, res.Header().Get("Location")), http.StatusOK, "Team 1&#39;s round has started")
}

func TestAFileTooLargeIsRefusedNotAnError(t *testing.T) {
	router := server.NewLocalhostRouter(newDeps(t))
	large := strings.Repeat("x", 7<<20)
	assertRefused(t, router, postCSV(t, router, large), "The file cannot be read.")
	assertRefused(t, router, confirmImport(t, router, large), "The file cannot be read.")
}

// refusals gives the placeholders of each refusal the code makes, by code: the literal arguments of refuse().
func refusals(t *testing.T) map[string][]string {
	t.Helper()
	found := map[string][]string{contest.RefusedStale: nil}
	for _, dir := range []string{".", "../contest"} {
		packages, err := parser.ParseDir(token.NewFileSet(), dir, func(file fs.FileInfo) bool { return !strings.HasSuffix(file.Name(), "_test.go") }, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, pkg := range packages {
			ast.Inspect(pkg, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				if name, ok := call.Fun.(*ast.Ident); !ok || name.Name != "refuse" {
					return true
				}
				code, ok := literal(call.Args[0])
				if !ok {
					return true
				}
				var names []string
				for i := 1; i < len(call.Args); i += 2 {
					name, ok := literal(call.Args[i])
					if !ok {
						t.Errorf("refusal %q has a placeholder with a computed name", code)
					}
					names = append(names, name)
				}
				slices.Sort(names)
				if before, seen := found[code]; seen && !slices.Equal(before, names) {
					t.Errorf("refusal %q is made with the placeholders %q and %q", code, before, names)
				}
				found[code] = names
				return true
			})
		}
	}
	return found
}

func literal(expr ast.Expr) (string, bool) {
	text, ok := expr.(*ast.BasicLit)
	if !ok || text.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(text.Value)
	return value, err == nil
}

func TestEveryRefusalHasWordsInBothLanguages(t *testing.T) {
	pages := newDeps(t).Web
	made := refusals(t)
	if len(made) < 40 {
		t.Fatalf("only %d refusals found in the code", len(made))
	}
	for _, lang := range web.Langs {
		texts, err := pages.Texts(lang, "error.")
		if err != nil {
			t.Fatal(err)
		}
		for key := range texts {
			if _, ok := made[strings.TrimPrefix(key, "error.")]; !ok {
				t.Errorf("%s words a refusal nothing makes: %s", lang, key)
			}
		}
		for code, want := range made {
			got, known := pages.Placeholders(lang, "error."+code)
			slices.Sort(got)
			if !known || !slices.Equal(got, want) {
				t.Errorf("%s words of refusal %q: found %v, placeholders %q, want %q", lang, code, known, got, want)
			}
		}
	}
}
