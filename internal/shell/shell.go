// Package shell runs both halves of the program, Steam and Epic, behind one loopback address.
package shell

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"io/fs"
	"net"
	"net/http"
	"os"
	"time"

	"carryon/internal/common"
	"carryon/internal/epicapp"
	"carryon/internal/steamapp"
)

type Shell struct {
	Steam *steamapp.App
	Epic  *epicapp.App

	token string
	host  string
	ui    fs.FS
}

func New(ui fs.FS, version string) *Shell {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	st, gate := common.Load(), &common.Gate{}
	return &Shell{
		Steam: steamapp.New(version, st, gate), Epic: epicapp.New(version, st, gate),
		ui: ui, token: hex.EncodeToString(b),
	}
}

// Busy reports whether a transfer is running.
func (s *Shell) Busy() bool { return s.Steam.Busy() || s.Epic.Busy() }

// Idle returns how long no window has been connected.
func (s *Shell) Idle() time.Duration { return min(s.Steam.Idle(), s.Epic.Idle()) }

// Listen starts the server and returns the address to open.
func (s *Shell) Listen() (string, error) {
	port := "0"
	if p := os.Getenv("CARRYON_PORT"); p != "" {
		port = p
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return "", err
	}
	s.host = l.Addr().String()
	srv := &http.Server{Handler: s.guard(s.routes()), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(l) }()
	go s.Steam.Recover()
	go s.Epic.Recover()
	return "http://" + s.host + "/?t=" + s.token, nil
}

func (s *Shell) routes() http.Handler {
	m := http.NewServeMux()
	m.Handle("/", http.FileServerFS(s.ui))
	m.Handle("/steam/api/", http.StripPrefix("/steam", s.Steam.Routes()))
	m.Handle("/epic/api/", http.StripPrefix("/epic", s.Epic.Routes()))
	return m
}

const cookie = "carryon"

// guard keeps other programs and web pages away from the API: only the window that was opened
// with the secret address gets the cookie, and the Host check stops DNS rebinding.
func (s *Shell) guard(next http.Handler) http.Handler {
	ok := func(t string) bool { return subtle.ConstantTimeCompare([]byte(t), []byte(s.token)) == 1 }
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; frame-ancestors 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Host != s.host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/" && ok(r.URL.Query().Get("t")) {
			http.SetCookie(w, &http.Cookie{Name: cookie, Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		} else if c, err := r.Cookie(cookie); err != nil || !ok(c.Value) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("X-CarryOn") != "1" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
