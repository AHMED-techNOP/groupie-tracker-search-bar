package groupie

import (
	"fmt"
	"net/http"
	"text/template"
)

func ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		http.ServeFile(w, r, "Error/405.html")
		return
	}
	// Extract artist ID from URL
	// artistID := r.URL.Query().Get("id")
	artistID := r.PathValue("id")

	// id, err := strconv.Atoi(artistID)
	// if err != nil {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.ServeFile(w, r, "Error/400.html")
	// 	return
	// }

	artists, err := FetchArtists()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	locations, err := FetchLocations()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	dates, err := FetchDates()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}
	relations, err := FetchRelations()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}

	// Find the selected artist by ID
	found := false
	var selectedArtist Artist
	for _, artist := range artists {
		if artistID == fmt.Sprintf("%d", artist.ID) {
			selectedArtist = artist
			found = true
			break
		}
	}

	// If no artist is found
	if !found {
		w.WriteHeader(http.StatusNotFound)
		http.ServeFile(w, r, "Error/404.html")
		return
	}

	// Find the corresponding locations for this artist
	var artistLocations []string
	for _, loc := range locations {
		if loc.ID == selectedArtist.ID {
			artistLocations = loc.Locations
			break
		}
	}

	// Find the corresponding dates for this artist
	var artistDates []string
	for _, date := range dates {
		if date.ID == selectedArtist.ID {
			artistDates = date.Dates
			break
		}
	}

	// Find the corresponding relations (dates and locations) for this artist
	var artistRelations map[string][]string
	for _, relation := range relations {
		if relation.ID == selectedArtist.ID {
			artistRelations = relation.Relations
			break
		}
	}

	// Prepare the data to pass to the template
	data := ArtistDetailPageData{
		Artist:    selectedArtist,
		Locations: artistLocations,
		Dates:     artistDates,
		Relations: artistRelations,
	}

	// Parse and render the artist details template
	tmpl, err := template.ParseFiles("templates/artist_detail.html")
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
