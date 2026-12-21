package server_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/mofleury/puzzle-contest-timer/server"
)

var logRowPattern = regexp.MustCompile(`(?s)<tr[^>]*>.*?</tr>`)

func TestAnOrganizerEventShowsTheOrganizerAsItsSenderTheRoundStartIncluded(t *testing.T) {
	deps := newDeps(t)
	historyContest(t, deps)
	router := server.NewLocalhostRouter(deps)
	cases := []struct{ lang, kind, sender string }{
		{"en", "Round started", "Organizer"},
		{"en", "Round start corrected", "Organizer"},
		{"fr", "Round started", "Organisateur"},
	}
	for _, c := range cases {
		res := get(t, router, "/log?round=r1&lang="+c.lang)
		assertPage(t, res, http.StatusOK)
		found := false
		for _, row := range logRowPattern.FindAllString(res.Body.String(), -1) {
			if strings.Contains(row, `title="`+c.kind+`"`) || strings.Contains(row, `title="`+translatedKind(c.lang, c.kind)+`"`) {
				found = true
				if !strings.Contains(row, `<td title="`+c.sender+`">`+c.sender+`</td>`) {
					t.Errorf("%s, %s: sender is not %q in %s", c.lang, c.kind, c.sender, row)
				}
			}
		}
		if !found {
			t.Errorf("%s: no %q row", c.lang, c.kind)
		}
	}
}

func translatedKind(lang, kind string) string {
	if lang == "fr" && kind == "Round started" {
		return "Manche démarrée"
	}
	return kind
}
