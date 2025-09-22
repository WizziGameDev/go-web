package go_web

import (
	"embed"
	"io/fs"
	"net/http"
	"testing"
)

/*
	Secara gak langsung kalau pakai /static/ (atau pakai ulr lain, pada file server dibelakangnya
	akan menjadi /resources/static/name_file , jadi ini akan meyebabkan 404 not found
	kita harus menghilangkan static nya dengan cara
	http.StripPrefix("/static", name_dir_embed)
*/

//go:embed resources
var resource embed.FS

func TestFileResourceWithEmbed(t *testing.T) {
	// masuk ke direktori resources terlebih dahulu (wajib)
	dir, err := fs.Sub(resource, "resources")
	if err != nil {
		t.Fatal(err)
	}

	// baca file servernya
	fileServer := http.FileServer(http.FS(dir))

	mux := http.NewServeMux()

	// hilangkan path /static nya agar bisa dibaca
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: mux,
	}

	err = server.ListenAndServe()
	if err != nil {
		t.Fatal(err)
	}
}
