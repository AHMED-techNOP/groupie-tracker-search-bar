package groupie

import (
	"net/http"
	"os"
	"strings"
)

func StaticHandle(w http.ResponseWriter, r *http.Request) {
	fs := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	_, err := os.Stat("." + r.URL.Path)
	if strings.HasSuffix(r.URL.Path, "/") || err != nil {
		if len(r.URL.Path) != 8 {
			w.WriteHeader(http.StatusNotFound)
			http.ServeFile(w, r, "Error/404.html")
			return
		}
		w.WriteHeader(http.StatusForbidden)
		http.ServeFile(w, r, "Error/403.html")
		return
	}
	fs.ServeHTTP(w, r)
}
