package server

import "testing"

func TestAFormComesBackOnlyToAPageOfThisAppAtOrUnderItsHome(t *testing.T) {
	for _, test := range []struct{ asked, home, want string }{
		{"/log?round=r1&only=3", "/", "/log?round=r1&only=3"},
		{"/#flags", "/", "/#flags"},
		{"/setup/teams?number=7&round=r1&team=new", "/setup", "/setup/teams?number=7&round=r1&team=new"},
		{"/setup?switched=1&undo=2", "/setup", "/setup"},
		{"/setup/teams?e_name=Twins&e_round=Duo&error=team_name_used&round=r1&undone=1", "/setup/teams", "/setup/teams?round=r1"},
		{"/judges?contest_error=contest_name&lang=fr", "/", "/judges?lang=fr"},
		{"/setup/teams", "/setup/participants", "/setup/participants"},
		{"/setupelse", "/setup", "/setup"},
		{"/log", "/setup", "/setup"},
		{"", "/judges", "/judges"},
		{"evil", "/", "/"},
		{"//evil.example", "/", "/"},
		{"https://evil.example/setup", "/setup", "/setup"},
		{"javascript:alert(1)", "/", "/"},
		{`/\evil.example`, "/", "/"},
		{"/%5Cevil.example", "/", "/"},
		{"/%2Fevil.example", "/", "/"},
		{"/a\nb", "/", "/"},
	} {
		if got := returnPage(test.asked, test.home).String(); got != test.want {
			t.Errorf("returnPage(%q, %q) = %q, want %q", test.asked, test.home, got, test.want)
		}
	}
}
