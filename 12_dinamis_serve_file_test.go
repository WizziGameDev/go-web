package go_web

import (
	"embed"
	"net/http"
	"testing"
)

/*
	Menggunakan ServeFile untuk dinamis url dengan mengembalikan file/gambar tertentu
*/

func dinamisServeFile(w http.ResponseWriter, r *http.Request) {

	if r.URL.Query().Get("name") != "" {
		http.ServeFile(w, r, "./resources/index.html")
	} else {
		http.ServeFile(w, r, "./resources/bro.txt")
	}
}

func TestDinamisServeFile(t *testing.T) {

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: http.HandlerFunc(dinamisServeFile),
	}

	err := server.ListenAndServe()
	if err != nil {
		t.Fatal(err)
	}
}

/*
	Menggunakan golang embed serta dinamis url
	Tentu saja disini menggunakan ServeFileFS untuk embed value

	Cara penggunaannya:
	http.ServeFileFS(writer, request, variable_embed, "dir_resource/../name_file")
*/

//go:embed resources
var resourcesEmbed embed.FS

func ServeFileEmbed(writer http.ResponseWriter, request *http.Request) {

	if request.URL.Query().Get("name") != "" {
		http.ServeFileFS(writer, request, resourcesEmbed, "resources/index.html")
	} else {
		http.ServeFileFS(writer, request, resourcesEmbed, "resources/bro.txt")
	}
}

func TestServeFileEmbed(t *testing.T) {
	server := http.Server{
		Addr:    "localhost:8090",
		Handler: http.HandlerFunc(ServeFileEmbed),
	}

	err := server.ListenAndServe()
	if err != nil {
		t.Fatal(err)
	}
}
