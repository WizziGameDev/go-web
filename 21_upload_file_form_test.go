package go_web

import (
	"html/template"
	"io"
	"net/http"
	"os"
	"testing"
)

func uploadForm(t http.ResponseWriter, req *http.Request) {
	files, err := template.ParseFiles("templates/upload.form.gohtml")
	if err != nil {
		panic(err)
	}

	err = files.ExecuteTemplate(t, "upload.form.gohtml", nil)

	if err != nil {
		panic(err)
	}
}

func Upload(t http.ResponseWriter, req *http.Request) {
	// Atur maksimal size file nya
	err := req.ParseMultipartForm(32 << 20) // 32MB max size file
	if err != nil {
		panic(err)
	}

	// Ambil file nya
	file, header, err := req.FormFile("file")
	if err != nil {
		panic(err)
	}

	// Buat destination file nya
	destination, err := os.Create("./resources/" + header.Filename)
	if err != nil {
		panic(err)
	}

	// Copy file ke destination
	_, err = io.Copy(destination, file)
	if err != nil {
		panic(err)
	}

	// Ambil value form input name
	name := req.PostFormValue("name")

	must := template.Must(template.ParseFiles("templates/success.form.gohtml"))

	err = must.ExecuteTemplate(t, "success.form.gohtml", map[string]interface{}{
		"Name": name,
		"File": "/static/" + header.Filename,
	})
	if err != nil {
		panic(err)
	}
}

func TestUploadForm(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", uploadForm)
	mux.HandleFunc("/upload", Upload)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./resources"))))

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
