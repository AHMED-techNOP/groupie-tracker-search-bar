package groupie

import (
	"net/http"
	"text/template"
)



func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.ServeFile(w, r, "Error/405.html")
		return
	}

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	artists, err := FetchArtists()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}

	// Prepare the data with only artist images for the home page
	data := ArtistsPageData{
		Artists: artists,
	}

	// Parse and execute the template for the homepage (artist images)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
}
