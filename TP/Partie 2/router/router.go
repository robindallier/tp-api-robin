package router

import (
	"net/http"
	"TpSpotify/controller"
	"fmt"
)

func Server() {


	imgServer := http.FileServer(http.Dir("./image"))
	http.Handle("/image/", http.StripPrefix("/image/", imgServer))

	fileServer := http.FileServer(http.Dir("./stylecss"))
	http.Handle("/stylecss/", http.StripPrefix("/stylecss/", fileServer))

	http.HandleFunc("/track/laylow", controller.TrackLaylowHandler)
	http.HandleFunc("/album/damso", controller.AlbumDamsoHandler)
	http.HandleFunc("/", controller.IndexPage)


	fmt.Println("Le serveur est lancé sur http://localhost:8080")


	http.ListenAndServe(":8080", nil)
}