package oauth

import (
	_ "embed"
	"net/http"
)

//go:embed home.html
var homeHTML []byte

//go:embed privacy.html
var privacyHTML []byte

func serveStaticHTML(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(body)
}

// Home serves the public landing page required for Google OAuth brand verification.
func Home(w http.ResponseWriter, _ *http.Request) {
	serveStaticHTML(w, homeHTML)
}

// Privacy serves the public privacy policy page required for Google OAuth brand verification.
func Privacy(w http.ResponseWriter, _ *http.Request) {
	serveStaticHTML(w, privacyHTML)
}
