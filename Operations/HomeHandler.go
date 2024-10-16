package groupie

import (
	"fmt"
	"net/http"
	"text/template"
)

type data struct {
	Artist   []Artist
	Location []Location
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.ServeFile(w, r, "Error/405.html")
		return
	}

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		http.ServeFile(w, r, "Error/404.html")
		return
	}

	artists, _, _, _, err := Fetch("artist")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	_, locations, _, _, err := Fetch("location")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}

	// Parse and execute the template for the homepage (artist images)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}

	data := data{
		Artist:   artists,
		Location: locations,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		fmt.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
}
