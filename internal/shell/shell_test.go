package shell

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGuardAndRoutes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	s := New(fstest.MapFS{"index.html": {Data: []byte("shell")}, "epic/index.html": {Data: []byte("epic")}}, "test")
	s.Steam.Second, s.Epic.Second = true, true // leave this computer's games alone
	address, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(address)
	base := "http://" + u.Host
	status := func(c *http.Client, method, path string, header bool) int {
		r, _ := http.NewRequest(method, base+path, strings.NewReader(`{"bytes":true}`))
		if header {
			r.Header.Set("X-CarryOn", "1")
		}
		res, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	stranger := &http.Client{}
	for _, p := range []string{"/", "/epic/", "/steam/api/state", "/epic/api/state", "/?t=wrong"} {
		if c := status(stranger, "GET", p, false); c != http.StatusForbidden {
			t.Errorf("%s without the cookie: %d", p, c)
		}
	}
	jar, _ := cookiejar.New(nil)
	window := &http.Client{Jar: jar}
	for _, p := range []string{"/?t=" + u.Query().Get("t"), "/epic/", "/steam/api/state", "/epic/api/state", "/steam/api/drives"} {
		if c := status(window, "GET", p, false); c != http.StatusOK {
			t.Errorf("%s: %d", p, c)
		}
	}
	if c := status(window, "POST", "/steam/api/settings", false); c != http.StatusForbidden {
		t.Errorf("POST without the header: %d", c)
	}
	if c := status(window, "POST", "/steam/api/settings", true); c != http.StatusOK || !settingsBytes(window, base) {
		t.Errorf("settings: %d", c)
	}
}

func settingsBytes(c *http.Client, base string) bool {
	res, err := c.Get(base + "/epic/api/state") // changed through the other half
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var v struct {
		Settings struct {
			Bytes bool `json:"bytes"`
		} `json:"settings"`
	}
	return json.NewDecoder(res.Body).Decode(&v) == nil && v.Settings.Bytes
}
