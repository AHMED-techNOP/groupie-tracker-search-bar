package groupie

import (
	"net/http"
	"os"
)

func StaticHandle(w http.ResponseWriter, r *http.Request) {
	fs := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	_, err := os.Stat("." + r.URL.Path)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		http.ServeFile(w, r, "Error/404.html")
		return
	}
	if r.URL.Path == "/static/" {
		w.WriteHeader(http.StatusForbidden)
		http.ServeFile(w, r, "Error/403.html")
		return
	}
	fs.ServeHTTP(w, r)
}
