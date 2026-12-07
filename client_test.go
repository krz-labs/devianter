package devianter

import (
	"net/http"
	"testing"
	"time"
)

// A client built from a browser session cookie must send that cookie, not
// fetch a guest one: UpdateCSRF's "cookie == \"\"" branch has to stay closed.
func TestNewClientWithCookieKeepsCookie(t *testing.T) {
	c := NewClientWithCookie("auth=abc; auth_secure=def")
	if c.cookie != "auth=abc; auth_secure=def" {
		t.Errorf("cookie was not kept, got %q", c.cookie)
	}
}

// A guest client starts with no cookie, so UpdateCSRF will fetch one.
func TestNewClientStartsGuest(t *testing.T) {
	c := NewClient()
	if c.cookie != "" || c.token != "" {
		t.Errorf("a new client should be empty, got cookie %q token %q", c.cookie, c.token)
	}
}

// session() hands out the cookie and token as one snapshot.
func TestClientSessionSnapshot(t *testing.T) {
	c := &Client{cookie: "auth=abc", token: "tok"}
	cookie, token := c.session()
	if cookie != "auth=abc" || token != "tok" {
		t.Errorf("got (%q, %q), want (%q, %q)", cookie, token, "auth=abc", "tok")
	}
}

// Group(name) binds the profile to the client's session; a directly constructed
// Group falls back to the package's default guest client.
func TestGroupSessionBinding(t *testing.T) {
	c := NewClient()
	if g := c.Group("someuser"); g.session() != c {
		t.Error("Client.Group should bind the client's session")
	}
	if g := (Group{Name: "someuser"}); g.session() != defaultClient {
		t.Error("a plain Group should use the default guest client")
	}
}

// UpdateCSRF folds the homepage's Set-Cookie into the client's cookie, so the
// CSRF token and the userinfo cookie it is bound to are sent together.
func TestMergeCookies(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	tests := []struct {
		name   string
		header string
		set    []*http.Cookie
		want   string
	}{
		{"append", "auth=a; auth_secure=b", []*http.Cookie{{Name: "userinfo", Value: "u"}}, "auth=a; auth_secure=b; userinfo=u"},
		{"replace in place", "auth=a; userinfo=old; x=1", []*http.Cookie{{Name: "userinfo", Value: "new"}}, "auth=a; userinfo=new; x=1"},
		{"delete by max-age", "auth=a; userinfo=u", []*http.Cookie{{Name: "userinfo", Value: "u", MaxAge: -1}}, "auth=a"},
		{"delete by expires", "auth=a; userinfo=u", []*http.Cookie{{Name: "auth", Value: "x", Expires: past}}, "userinfo=u"},
		{"delete absent", "auth=a", []*http.Cookie{{Name: "gone", Value: ""}}, "auth=a"},
		{"guest from empty", "", []*http.Cookie{{Name: "userinfo", Value: "u"}, {Name: "td", Value: "1"}}, "userinfo=u; td=1"},
		{"no set-cookie", " auth=a ;auth_secure=b;", nil, "auth=a; auth_secure=b"},
	}
	for _, tt := range tests {
		if got := mergeCookies(tt.header, tt.set); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// The homepage embeds its initial state as JSON inside an escaped JS string.
func TestLoginState(t *testing.T) {
	tests := []struct {
		body string
		want int8
	}{
		{`window.__INITIAL_STATE__ = JSON.parse("{\"@@publicSession\":{\"isLoggedIn\":true,\"user\":{}}}")`, 1},
		{`window.__INITIAL_STATE__ = JSON.parse("{\"@@publicSession\":{\"isLoggedIn\":false}}")`, -1},
		{`{"isLoggedIn": false}`, -1},
		{`<html>no state here</html>`, 0},
	}
	for _, tt := range tests {
		if got := loginState(tt.body); got != tt.want {
			t.Errorf("loginState(%q) = %d, want %d", tt.body, got, tt.want)
		}
	}
}

func TestLoggedInUnknownBeforeUpdate(t *testing.T) {
	if in, known := NewClientWithCookie("auth=a").LoggedIn(); in || known {
		t.Errorf("got (%v, %v), want (false, false)", in, known)
	}
}
