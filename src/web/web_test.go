package web_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/mofleury/puzzle-contest-timer/web"
)

func translations(t *testing.T, lang string) map[string]string {
	t.Helper()
	data, err := fs.ReadFile(web.Embedded, "translations/"+lang+".json")
	if err != nil {
		t.Fatal(err)
	}
	var texts map[string]string
	if err := json.Unmarshal(data, &texts); err != nil {
		t.Fatal(err)
	}
	return texts
}

func TestTranslationFilesHaveTheSameKeysAndPlaceholders(t *testing.T) {
	placeholders := regexp.MustCompile(`\{[^}]*\}`)
	english := translations(t, "en")
	for _, lang := range web.Langs {
		texts := translations(t, lang)
		if got, want := slices.Sorted(maps.Keys(texts)), slices.Sorted(maps.Keys(english)); !slices.Equal(got, want) {
			t.Errorf("%s keys %v, en keys %v", lang, got, want)
		}
		for key, text := range texts {
			got := slices.Sorted(slices.Values(placeholders.FindAllString(text, -1)))
			want := slices.Sorted(slices.Values(placeholders.FindAllString(english[key], -1)))
			if !slices.Equal(got, want) {
				t.Errorf("%s %q placeholders %v, en has %v", lang, key, got, want)
			}
		}
	}
}

func newWeb(t *testing.T, files fs.FS, reload bool) *web.Web {
	t.Helper()
	w, err := web.New(files, reload, "dev")
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func render(t *testing.T, w *web.Web, lang string, data any) string {
	t.Helper()
	var out strings.Builder
	if err := w.Render(&out, lang, "setup", data); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

type setupData struct {
	WarnMinutes int
	Header      headerData
	Tab         string
	Tabs        []struct{}
	Back        string
	Error       string
	Toast       *struct{}
	Contest     struct{ Name string }
	Rounds      []struct{}
}
type headerData struct {
	ContestID, Contest, ContestFull string
	Notice                          *struct {
		Text  string
		Error bool
	}
	Views, Langs []struct{}
	Status       statusData
	RefreshMS    int64
}
type statusData struct {
	ToDo, ClocksOff                                                 int
	ContestID, Tunnel, TunnelText, ClockJudge, ClockURL, RefreshURL string
}

func TestRenderTranslatesThePage(t *testing.T) {
	w := newWeb(t, web.Embedded, false)
	page := render(t, w, "fr", setupData{Header: headerData{Contest: "Puzzle <day>"}, Tab: "contest"})
	for _, want := range []string{`<html lang="fr">`, "Préparation du concours", "Puzzle &lt;day&gt;", "Pas encore de manche."} {
		if !strings.Contains(page, want) {
			t.Errorf("page has no %q:\n%s", want, page)
		}
	}
}

func TestTranslateRefusesUnknownKeysAndPlaceholders(t *testing.T) {
	w := newWeb(t, web.Embedded, false)
	if got, err := w.Translate("en", "admin.started_at", "time", "09:00", "date", "20.12.2026"); err != nil || got != "Started at 09:00 on 20.12.2026." {
		t.Errorf("got %q, %v", got, err)
	}
	for _, args := range [][]any{
		{"nope.key"},
		{"admin.started_at", "time", "09:00"},
		{"admin.started_at", "time", "09:00", "date", "20.12.2026", "extra", 1},
		{"admin.started_at", "time"},
	} {
		if _, err := w.Translate("en", args[0].(string), args[1:]...); err == nil {
			t.Errorf("Translate%v succeeded", args)
		}
	}
}

func copyOf(t *testing.T, files fs.FS) fstest.MapFS {
	t.Helper()
	copied := fstest.MapFS{}
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, name)
		copied[name] = &fstest.MapFile{Data: data}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return copied
}

func TestReloadShowsEditsWithoutARestart(t *testing.T) {
	files := copyOf(t, web.Embedded)
	reloading := newWeb(t, files, true)
	loadedOnce := newWeb(t, files, false)
	files["translations/en.json"].Data = []byte(strings.Replace(string(files["translations/en.json"].Data), "No round yet.", "Edited.", 1))

	if page := render(t, reloading, "en", setupData{Tab: "contest"}); !strings.Contains(page, "Edited.") {
		t.Errorf("reloading page did not change:\n%s", page)
	}
	if page := render(t, loadedOnce, "en", setupData{Tab: "contest"}); !strings.Contains(page, "No round yet.") {
		t.Errorf("embedded page changed:\n%s", page)
	}
}

func TestRenderPartGivesOneTemplateWithoutTheLayout(t *testing.T) {
	w := newWeb(t, web.Embedded, false)
	var out strings.Builder
	if err := w.RenderPart(&out, "fr", "screen", "body", struct {
		LaptopNowMS int64
		ContestName string
		Countdowns  []struct{}
		Rankings    []struct{}
		Choices     []struct{}
	}{}); err != nil {
		t.Fatal(err)
	}
	if page := out.String(); strings.Contains(page, "<html") || !strings.Contains(page, "Le temps restant s&#39;affichera ici") {
		t.Errorf("fragment:\n%s", page)
	}
}
