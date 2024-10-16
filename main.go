package main

import (
	"fmt"
	"net/http"

	x "groupie/Operations"
)

func main() {
	http.HandleFunc("/", x.HomeHandler)                    // Main page showing images
	http.HandleFunc("/Artist/{id}", x.ArtistDetailHandler) // Artist detail page
	http.HandleFunc("/searchBar", x.SearchBar)

	// http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	http.HandleFunc("/static/", x.StaticHandle)

	fmt.Println("http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
