package server

import (
	"net/http"
	"slices"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/web"
)

const langCookie = "lang"

// pickLang takes ?lang= (and keeps it in a cookie, so the choice holds on the next pages), else the cookie, else the
// browser's first supported language, else the page's default.
func pickLang(w http.ResponseWriter, r *http.Request, fallback string) string {
	if lang := r.URL.Query().Get("lang"); slices.Contains(web.Langs, lang) {
		http.SetCookie(w, &http.Cookie{Name: langCookie, Value: lang, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
		return lang
	}
	if cookie, err := r.Cookie(langCookie); err == nil && slices.Contains(web.Langs, cookie.Value) {
		return cookie.Value
	}
	for tag := range strings.SplitSeq(r.Header.Get("Accept-Language"), ",") {
		lang, _, _ := strings.Cut(strings.TrimSpace(tag), ";")
		lang, _, _ = strings.Cut(lang, "-")
		if lang = strings.ToLower(lang); slices.Contains(web.Langs, lang) {
			return lang
		}
	}
	return fallback
}
