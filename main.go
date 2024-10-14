package main

import (
	"fmt"
	"log"
	"net/http"

	x "groupie/Operations"
)

func main() {
	http.HandleFunc("/", x.HomeHandler)               // Main page showing images
	http.HandleFunc("/Artist/{id}", x.ArtistDetailHandler) // Artist detail page
	http.HandleFunc("/searchBar/{id}", x.SearchBar)

	// http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	http.HandleFunc("/static/", x.StaticHandle)

	fmt.Println("http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("error starting server : ", err)
	}
}
