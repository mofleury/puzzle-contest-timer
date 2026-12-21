// The judge page: an HTML shell carrying the judge texts of every language, and its files, all under /judge/ so the
// page's service worker can be scoped to that path alone. The page works in the browser through the judge API.
package server

import (
	"net/http"

	"github.com/mofleury/puzzle-contest-timer/web"
)

// judgePageLang is the language of the shell before the page's script picks the judge's own choice.
const judgePageLang = "fr"

type judgePageData struct {
	Texts              map[string]map[string]string
	RetryMS, ConfirmMS int64
}

func (h handlers) addJudgePage(mux *http.ServeMux) {
	mux.HandleFunc("GET /judge/{$}", h.judgePage)
	mux.Handle("GET /judge/", h.Web.Static())
}

func (h handlers) judgePage(w http.ResponseWriter, r *http.Request) {
	data := judgePageData{
		Texts:     map[string]map[string]string{},
		RetryMS:   h.Timings.JudgeRetry.Milliseconds(),
		ConfirmMS: h.Timings.JudgeConfirm.Milliseconds(),
	}
	for _, lang := range web.Langs {
		texts, err := h.Web.Texts(lang, "judge.")
		if err != nil {
			h.Log.Error("cannot read the judge texts", "lang", lang, "err", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		data.Texts[lang] = texts
	}
	h.renderPart(w, judgePageLang, "judge", "page", data)
}
