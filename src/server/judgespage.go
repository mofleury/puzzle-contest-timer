package server

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mofleury/puzzle-contest-timer/contest"
	"github.com/mofleury/puzzle-contest-timer/tunnel"
)

// Judges and devices (localhost only): the tunnel, the local network and the big screen as tiles, the judges with
// the PIN, and the display turned toward judges. Every QR code has one code per route, internet first while the
// tunnel is used, then each local address; the page shows one at a time. The tiles, the judges table and who has
// joined are fragments the shared refresh script fetches again.

const (
	// screenShowingFor is how long after its last fetch a big screen still counts as showing: longer than the
	// tunnel's 10 s refresh.
	screenShowingFor = 30 * time.Second
	// maxUsualClockGap is the gap beyond which a phone is pointed out, though its times are corrected.
	maxUsualClockGap = time.Minute
)

type judgesPage struct {
	Header     headerView
	Error      string
	Tiles      judgesTiles
	Judges     judgesView
	Joined     joinedView
	Pin        string
	JudgeCodes []routeCode
	ScreenCode []routeCode
	TunnelForm tunnelForm
}

type judgesTiles struct {
	Tunnel      tunnelStateView
	TunnelURL   string
	LocalLinks  []string
	Screen      bool
	ScreenAt    string
	ScreenRoute string
}

// routeCode is one route's QR code; Net is the colour of its network.
type routeCode struct {
	Key     string
	Net     string
	Label   string
	Link    *qrLink
	Current bool
	// KeyHelp says to keep the link private: the big screen's internet link carries the screen key.
	KeyHelp bool
}

type tunnelForm struct {
	Open         bool
	AuthtokenSet bool
	Address      string
	ConfigPath   string
	Result       *tunnelTestResult
	Error        string
}

type tunnelTestResult struct {
	Up      bool
	Message string
}

type joinedView struct {
	Count int
	Names string
}

func (h handlers) addJudgesPage(mux *http.ServeMux) {
	mux.HandleFunc("GET /judges", h.judgesPage)
	mux.HandleFunc("GET /judges/part/{part}", h.judgesPart)
	mux.HandleFunc("POST /judges/pin", h.form("/judges", h.newPin))
	mux.HandleFunc("POST /judges/{id}/sign-out", h.form("/judges", h.signOutJudge))
	mux.HandleFunc("GET /judges/tunnel", h.tunnelDialogPage)
	mux.HandleFunc("POST /judges/tunnel", h.saveAndTestTunnel)
	mux.HandleFunc("POST /judges/tunnel/use", h.useTunnel)
}

func (h handlers) judgesPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	h.renderJudges(w, r, lang, tunnelForm{})
}

// tunnelDialogPage is the view with the tunnel dialog open: where the language switch leads after Save and test.
func (h handlers) tunnelDialogPage(w http.ResponseWriter, r *http.Request) {
	lang := pickLang(w, r, "en")
	h.renderJudges(w, r, lang, tunnelForm{Open: true})
}

func (h handlers) renderJudges(w http.ResponseWriter, r *http.Request, lang string, form tunnelForm) {
	store := h.Contests.Current()
	state := store.State()
	cfg := h.loadConfig()
	form.AuthtokenSet = cfg.Authtoken != ""
	form.ConfigPath = h.Tunnel.Config.Path()
	if form.Address == "" {
		form.Address = cfg.Address
	}
	now := h.Now()
	page := judgesPage{
		Header:     h.header(lang, r, store, viewJudges),
		Error:      h.refusalIn(lang, r.URL.Query()),
		Tiles:      h.judgesTiles(lang, r, now),
		Pin:        state.JudgePin,
		TunnelForm: form,
	}
	var err error
	if page.JudgeCodes, err = h.judgeCodes(lang, r, state.JudgePin); err == nil {
		page.ScreenCode, err = h.screenCodes(lang, r, state.ScreenKey)
	}
	if err != nil {
		h.Log.Error("cannot make the QR codes", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	page.Judges = h.newJudgesView(lang, state, store.Events(), now)
	page.Joined = newJoinedView(state)
	h.render(w, lang, "judges", page)
}

func (h handlers) judgesPart(w http.ResponseWriter, r *http.Request) {
	store := h.Contests.Current()
	lang := pickLang(w, r, "en")
	state := store.State()
	now := h.Now()
	switch r.PathValue("part") {
	case "tiles":
		h.renderPart(w, lang, "judges", "judges_tiles", h.judgesTiles(lang, r, now))
	case "table":
		h.renderPart(w, lang, "judges", "judges_table", h.newJudgesView(lang, state, store.Events(), now))
	case "joined":
		h.renderPart(w, lang, "judges", "judges_joined", newJoinedView(state))
	default:
		http.NotFound(w, r)
	}
}

func (h handlers) judgesTiles(lang string, r *http.Request, now time.Time) judgesTiles {
	tiles := judgesTiles{Tunnel: h.tunnelState(lang), LocalLinks: localJudgeAddresses(r)}
	if tiles.Tunnel.Up {
		tiles.TunnelURL = h.TunnelURL()
	}
	if route, at, ok := h.Screens.latest(); ok && now.Sub(at) < screenShowingFor {
		tiles.Screen = true
		tiles.ScreenAt = h.ago(lang, now.Sub(at))
		if route != "" {
			tiles.ScreenRoute = h.tr(lang, "judges.route_"+route)
		}
	}
	return tiles
}

func newJoinedView(state contest.State) joinedView {
	var names []string
	for _, judge := range contest.SignedInJudges(state) {
		names = append(names, judge.Name)
	}
	return joinedView{Count: len(names), Names: strings.Join(names, ", ")}
}

// ago is a duration as the judges table shows it: seconds under a minute, then minutes.
func (h handlers) ago(lang string, d time.Duration) string {
	if d < time.Minute {
		return h.tr(lang, "judges.ago_s", "seconds", int(max(d, 0)/time.Second))
	}
	return h.tr(lang, "judges.ago_min", "minutes", int(d/time.Minute))
}

// judgeCodes are the codes that open the judge page with the PIN filled in. The display opens on internet while the
// tunnel is up, else on the first local address.
func (h handlers) judgeCodes(lang string, r *http.Request, pin string) ([]routeCode, error) {
	if pin == "" {
		return nil, nil
	}
	fragment := "#" + url.Values{"pin": {pin}}.Encode()
	var internet string
	if tunnelURL := h.TunnelURL(); tunnelURL != "" && h.Tunnel.Runner.State().Status == tunnel.Up {
		internet = strings.TrimSuffix(tunnelURL, "/") + "/judge/" + fragment
	}
	var local []string
	for _, address := range localJudgeAddresses(r) {
		local = append(local, address+fragment)
	}
	codes, err := h.routeCodes(lang, h.tunnelUsed(), internet, local)
	if len(codes) > 0 {
		pickFirstUp(codes)
	}
	return codes, err
}

// screenCodes are the big screen's codes: the local network first, its preferred route, then internet.
func (h handlers) screenCodes(lang string, r *http.Request, key string) ([]routeCode, error) {
	var internet string
	if tunnelURL := h.TunnelURL(); tunnelURL != "" && key != "" {
		internet = strings.TrimSuffix(tunnelURL, "/") + "/screen/?" + url.Values{"key": {key}}.Encode()
	}
	var local []string
	port := localPortOf(r)
	for _, ip := range localNetworkIPs() {
		local = append(local, "http://"+net.JoinHostPort(ip.String(), port)+"/screen/")
	}
	codes, err := h.routeCodes(lang, h.tunnelUsed(), internet, local)
	for i := range codes {
		codes[i].KeyHelp = codes[i].Net == contest.RouteInternet
	}
	if i := slices.IndexFunc(codes, func(c routeCode) bool { return c.Net == contest.RouteLocal }); i >= 0 {
		codes[i].Current = true
	} else {
		pickFirstUp(codes)
	}
	return codes, err
}

func (h handlers) tunnelUsed() bool {
	return h.Tunnel.Runner.State().Status != tunnel.Unused
}

// routeCodes lists internet when the tunnel is used (disabled, with no code, while internet is ""), then each local
// link.
func (h handlers) routeCodes(lang string, tunnelUsed bool, internet string, local []string) ([]routeCode, error) {
	var codes []routeCode
	if tunnelUsed {
		code := routeCode{Key: contest.RouteInternet, Net: contest.RouteInternet, Label: h.tr(lang, "judges.route_button_internet_off")}
		if internet != "" {
			link, err := newQRLink(internet)
			if err != nil {
				return nil, err
			}
			code.Link, code.Label = &link, h.tr(lang, "judges.route_button_internet")
		}
		codes = append(codes, code)
	}
	for i, address := range local {
		link, err := newQRLink(address)
		if err != nil {
			return nil, err
		}
		code := routeCode{Key: fmt.Sprintf("%s-%d", contest.RouteLocal, i), Net: contest.RouteLocal, Link: &link,
			Label: h.tr(lang, "judges.route_button_local")}
		if len(local) > 1 {
			parsed, _ := url.Parse(address)
			code.Label = h.tr(lang, "judges.route_button_local_at", "address", parsed.Host)
		}
		codes = append(codes, code)
	}
	return codes, nil
}

func pickFirstUp(codes []routeCode) {
	for i := range codes {
		if codes[i].Link != nil {
			codes[i].Current = true
			return
		}
	}
}

func localJudgeAddresses(r *http.Request) []string {
	var addresses []string
	port := localPortOf(r)
	for _, ip := range localNetworkIPs() {
		addresses = append(addresses, "http://"+net.JoinHostPort(ip.String(), port)+"/judge/")
	}
	return addresses
}

type judgesView struct {
	ContestID string
	Pin       string
	Rows      []judgeRow
}

type judgeRow struct {
	ID          string
	RowID       string
	Name        string
	Route       string
	SignedInAt  string
	LastMessage string
	ClockGap    string
	// ClockAlert says what is unusual with the phone's clock, empty when nothing is.
	ClockAlert string
	Reports    int
}

func (h handlers) newJudgesView(lang string, state contest.State, events []contest.Event, now time.Time) judgesView {
	type seen struct {
		last   time.Time
		finish *contest.FinishRecorded
	}
	byJudge := map[string]*seen{}
	touch := func(judge string, at time.Time) *seen {
		s := byJudge[judge]
		if s == nil {
			s = &seen{}
			byJudge[judge] = s
		}
		if at.After(s.last) {
			s.last = at
		}
		return s
	}
	for _, e := range events {
		switch p := e.Payload.(type) {
		case contest.FinishRecorded:
			touch(p.Judge, e.At).finish = &p
		case contest.FinishCancelled:
			touch(p.Judge, e.At)
		case contest.CountRecorded:
			touch(p.Judge, e.At)
		}
	}
	reports := map[string]int{}
	for _, report := range state.Reports() {
		if !report.Cancelled {
			reports[report.Judge]++
		}
	}
	view := judgesView{ContestID: state.ContestID, Pin: state.JudgePin}
	for _, judge := range contest.SignedInJudges(state) {
		row := judgeRow{ID: judge.ID, RowID: judgeRowID(judge.ID), Name: judge.Name, SignedInAt: laptopClock(judge.SignedInAt),
			Reports: reports[judge.ID]}
		if judge.Route != "" {
			row.Route = h.tr(lang, "judges.route_"+judge.Route)
		}
		if s := byJudge[judge.ID]; s != nil {
			row.LastMessage = h.ago(lang, now.Sub(s.last))
			if s.finish != nil {
				row.ClockGap, row.ClockAlert = h.clockOf(lang, *s.finish)
			}
		}
		view.Rows = append(view.Rows, row)
	}
	return view
}

// clockOf words the clock gap of a phone at its last finish, and what is unusual with it, if anything.
func (h handlers) clockOf(lang string, p contest.FinishRecorded) (gap, alert string) {
	latest := p.ClockGap().Latest(p.NextClockGap)
	gap = h.clockGapWords(lang, latest)
	if p.ClockCorrected() && wholeSeconds(latest) != 0 {
		gap = h.tr(lang, "clock.corrected", "gap", gap)
	}
	switch {
	case p.ClockMoved():
		alert = h.tr(lang, "judges.clock_moved")
	case latest.Duration().Abs() > maxUsualClockGap:
		alert = h.tr(lang, "judges.clock_far")
	}
	return gap, alert
}

func wholeSeconds(gap contest.ClockGap) time.Duration { return gap.Duration().Round(time.Second) }

// clockGapWords never gives a signed number: nobody could tell which clock it was about.
func (h handlers) clockGapWords(lang string, gap contest.ClockGap) string {
	switch d := wholeSeconds(gap); {
	case d > 0:
		return h.tr(lang, "clock.ahead", "gap", gapLength(d))
	case d < 0:
		return h.tr(lang, "clock.behind", "gap", gapLength(-d))
	}
	return h.tr(lang, "clock.right")
}

func gapLength(d time.Duration) string {
	hours, minutes, seconds := int(d/time.Hour), int(d/time.Minute)%60, int(d/time.Second)%60
	switch {
	case hours > 0:
		return fmt.Sprintf("%d\u00a0h %d\u00a0min", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%d\u00a0min %d\u00a0s", minutes, seconds)
	}
	return fmt.Sprintf("%d\u00a0s", seconds)
}
