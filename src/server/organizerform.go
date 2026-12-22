package server

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mofleury/puzzle-contest-timer/contest"
)

// The way in and out of every form that acts on the open contest. A form names the contest its page showed: pages of
// two contests look alike and use the same round IDs, so a form of another contest than the open one changes nothing.

// contestField is the hidden field "form_contest" of web/templates/layout.html.
const contestField = "contest"

// organizerForm is a form checked to be about the open contest, whose store it keeps even if another is opened since.
type organizerForm struct {
	*http.Request
	Store *contest.Store
	Lang  string
	home  string
}

// outcome is what a form did, once it was not refused.
type outcome struct {
	// GoTo is the page shown next; nil for the page the form was sent from.
	GoTo *url.URL
	// UndoID is the setup's save that page offers to undo, 0 for none.
	UndoID int
	// Decided is what a script that asked for JSON gets instead of a page.
	Decided decided
}

// errIncompleteForm is a form no page of this app sends.
var errIncompleteForm = errors.New("incomplete form")

// form handles the forms sent to one address. home is the page they come back to, with the pages under it.
func (h handlers) form(home string, handle func(organizerForm) (outcome, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := h.takeForm(w, r, home)
		if !ok {
			return
		}
		result, err := handle(f)
		h.answerForm(w, f, result, err)
	}
}

// takeForm is for the handlers that may show a page of their own instead of using answerForm. When it gives false, the
// form is already answered.
func (h handlers) takeForm(w http.ResponseWriter, r *http.Request, home string) (organizerForm, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	f := organizerForm{Request: r, Store: h.Contests.Current(), Lang: pickLang(w, r, "en"), home: home}
	err := readForm(r)
	if err == nil && r.PostForm.Get(contestField) != f.Store.State().ContestID {
		err = refuse("other_contest")
	}
	if err != nil {
		h.answerForm(w, f, outcome{}, err)
		return organizerForm{}, false
	}
	return f, true
}

func readForm(r *http.Request) error {
	if kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); kind == "multipart/form-data" {
		if err := r.ParseMultipartForm(maxImportBytes); err != nil {
			return refuse("csv_unreadable")
		}
		return nil
	}
	err := r.ParseForm()
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return refuse("csv_unreadable")
	}
	if err != nil {
		return errIncompleteForm
	}
	return nil
}

// page is the page the form was sent from.
func (f organizerForm) page() *url.URL { return returnPage(f.FormValue("back"), f.home) }

// answerForm shows the next page, or the page the form was sent from with the refusal. A script that asked for JSON
// gets what was decided, or 422 with the refusal.
func (h handlers) answerForm(w http.ResponseWriter, f organizerForm, result outcome, err error) {
	refusal, isRefusal := err.(formError)
	switch {
	case err == errIncompleteForm:
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	case err != nil && !isRefusal:
		h.Log.Error("cannot record form", "path", f.URL.Path, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	case wantsJSON(f.Request) && isRefusal:
		h.writeAnswer(w, http.StatusUnprocessableEntity, refused{Error: h.refusalWords(f.Lang, refusal), Stale: refusal.Code == contest.RefusedStale})
	case wantsJSON(f.Request):
		if undo := result.Decided.Undo; undo != nil {
			undo.Fields[contestField] = f.PostForm.Get(contestField)
		}
		h.writeAnswer(w, http.StatusOK, result.Decided)
	case isRefusal:
		http.Redirect(w, f.Request, withRefusal(f.page(), refusal).String(), http.StatusSeeOther)
	default:
		page := result.GoTo
		if page == nil {
			page = f.page()
		}
		if result.UndoID > 0 && isUnder(page, "/setup") {
			page = pageWith(page, "undo", strconv.Itoa(result.UndoID))
		}
		http.Redirect(w, f.Request, page.String(), http.StatusSeeOther)
	}
}

func (h handlers) writeAnswer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.Log.Error("cannot write a form's answer", "err", err)
	}
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

// passingArgs say what just happened: they belong to one showing of a page, not to its address.
var passingArgs = []string{errorArg, "undo", "undone", switchedArg, contestErrorArg}

const (
	errorArg = "error"
	// errorArgPrefix keeps a refusal's placeholders apart from the page's own settings (number, round).
	errorArgPrefix = "e_"
)

// returnPage is the page to come back to: the one asked for if it is home or under it, else home.
func returnPage(asked, home string) *url.URL {
	if page, ok := appPage(asked); ok && isUnder(page, home) {
		return page
	}
	return &url.URL{Path: home}
}

// appPage reads the address of a page of this app, so never one of another site, without its passing arguments.
func appPage(text string) (*url.URL, bool) {
	page, err := url.Parse(text)
	if err != nil || page.Scheme != "" || page.Host != "" || !strings.HasPrefix(page.Path, "/") ||
		strings.HasPrefix(page.Path, "//") || strings.Contains(page.Path, `\`) {
		return nil, false
	}
	query := page.Query()
	settings := len(query)
	for name := range query {
		if strings.HasPrefix(name, errorArgPrefix) {
			query.Del(name)
		}
	}
	for _, name := range passingArgs {
		query.Del(name)
	}
	if len(query) != settings {
		page.RawQuery = query.Encode()
	}
	return page, true
}

func isUnder(page *url.URL, home string) bool {
	return page.Path == home || strings.HasPrefix(page.Path, strings.TrimSuffix(home, "/")+"/")
}

// pageWith changes settings of a page, given as name, value pairs; an empty value removes one.
func pageWith(page *url.URL, pairs ...string) *url.URL {
	changed := *page
	query := changed.Query()
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1] == "" {
			query.Del(pairs[i])
		} else {
			query.Set(pairs[i], pairs[i+1])
		}
	}
	changed.RawQuery = query.Encode()
	return &changed
}

// formError is a user mistake in a form, of the same kind as a setup the model refuses: it becomes the translation key
// "error.<Code>" and its named placeholders.
type formError = contest.Refusal

func refuse(code string, args ...string) formError {
	e := formError{Code: code, Args: map[string]string{}}
	for i := 0; i+1 < len(args); i += 2 {
		e.Args[args[i]] = args[i+1]
	}
	return e
}

func withRefusal(page *url.URL, refusal formError) *url.URL {
	pairs := []string{errorArg, refusal.Code}
	for name, value := range refusal.Args {
		pairs = append(pairs, errorArgPrefix+name, value)
	}
	return pageWith(page, pairs...)
}

// refusalIn words the refusal a page's address carries, "" for none. An address can be typed, so an unknown code is
// none and a missing placeholder is empty.
func (h handlers) refusalIn(lang string, query url.Values) string {
	refusal := refuse(query.Get(errorArg))
	names, known := h.Web.Placeholders(lang, "error."+refusal.Code)
	if !known {
		return ""
	}
	for _, name := range names {
		refusal.Args[name] = query.Get(errorArgPrefix + name)
	}
	return h.refusalWords(lang, refusal)
}

func (h handlers) refusalWords(lang string, refusal formError) string {
	var args []any
	for name, value := range refusal.Args {
		args = append(args, name, value)
	}
	return h.tr(lang, "error."+refusal.Code, args...)
}
