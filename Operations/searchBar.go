package groupie

import (
	"fmt"
	"net/http"
	"strings"
	"text/template"
)

type Art struct{
	Artists []Artist
	Nart []Artist
	Location []Location
}

func SearchBar(w http.ResponseWriter, r *http.Request) {
	search := strings.ToLower(r.FormValue("search"))
	if len(search) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		http.ServeFile(w, r, "Error/400.html")
		return
	}
	// fmt.Println(search)

	// mi := r.FormValue("min")
	// ma := r.FormValue("max")

	// min, err := strconv.Atoi(mi)
	// if err != nil {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.ServeFile(w, r, "Error/400.html")
	// 	return
	// }
	// max, err := strconv.Atoi(ma)
	// if err != nil {
	// 	w.WriteHeader(http.StatusBadRequest)
	// 	http.ServeFile(w, r, "Error/400.html")
	// 	return
	// }

	artist, err := FetchArtists()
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

	var NewArt []Artist

	found := map[int]bool{}
	for _, artist := range artist {
		if strings.Contains(strings.ToLower(artist.Name), search) {
			NewArt = append(NewArt, artist)
			found[artist.ID] = true
		}
	}

	for _, artist := range artist {
		for _, Members := range artist.Members {
			if strings.Contains(strings.ToLower(Members), search) {
				if !found[artist.ID] {
					NewArt = append(NewArt, artist)
					found[artist.ID] = true
				}
			}
		}
	}

	for _, artist := range artist {
		if strings.Contains(fmt.Sprintf("%v", artist.CreationDate), search) {
			if !found[artist.ID] {
				NewArt = append(NewArt, artist)
				found[artist.ID] = true
			}
		}
	}

	for _, artist := range artist {
		if strings.Contains(strings.ToLower(artist.FirstAlbum), search) {
			if !found[artist.ID] {
				NewArt = append(NewArt, artist)
				found[artist.ID] = true
			}
		}
	}

	for _, artist := range artist {
		for _, location := range locations {
			for _, loc := range location.Locations {
				if strings.Contains(strings.ToLower(loc), search) {
					if artist.ID == location.ID && !found[artist.ID] {
						NewArt = append(NewArt, artist)
						found[artist.ID] = true
					}
				}
			}
		}
	}

	if len(NewArt) == 0 {
		w.WriteHeader(http.StatusNotFound)
		http.ServeFile(w, r, "Error/404.html")
		return
	}

	tmpl, err := template.ParseFiles("templates/search-bar.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.ServeFile(w, r, "Error/500.html")
		return
	}

	data := Art{
		Artists: artist,
		Nart: NewArt,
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
