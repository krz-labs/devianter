package devianter

import "testing"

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
