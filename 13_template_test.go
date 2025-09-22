package go_web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// HTML By File
func SimpleHTMLFile(writer http.ResponseWriter, request *http.Request) {
	t := template.Must(template.ParseFiles("templates/simple.gohtml"))

	// bagian param 3 akan mengisi {{.}} pada gohtml file
	t.ExecuteTemplate(writer, "simple.gohtml", "Nyobain Template HTML")
}

func TestSimpleHTMLFile(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090", nil)
	recorder := httptest.NewRecorder()

	SimpleHTMLFile(recorder, request)

	body, _ := io.ReadAll(recorder.Body)

	fmt.Println(string(body))
}

// GET ALL in 1 derectory with pattern regex
func SimpleHTMLDirectory(writer http.ResponseWriter, request *http.Request) {
	// Membaca semua jenis file dengan akhiran .gohtml, tidak perlu explisit menyebutkan nama file yang diambil
	t := template.Must(template.ParseGlob("templates/*.gohtml"))

	// Jika semua file dengan akhiran .gohtml yang diambil gaada yang sesuai, ga akan error
	t.ExecuteTemplate(writer, "simple.gohtml", "Nyobain Template HTML")
}

func TestSimpleHTMLDirectory(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090", nil)
	recorder := httptest.NewRecorder()

	SimpleHTMLDirectory(recorder, request)

	body, _ := io.ReadAll(recorder.Body)

	fmt.Println(string(body))
}

//go:embed templates/*.gohtml
var result embed.FS

// Embed HTML
func SimpleHTMLEmbed(writer http.ResponseWriter, request *http.Request) {
	// Menggunakan ParseFS untuk embed file
	t := template.Must(template.ParseFS(result, "templates/*.gohtml"))

	// Jika semua file dengan akhiran .gohtml yang diambil gaada yang sesuai, ga akan error
	t.ExecuteTemplate(writer, "simple.gohtml", "Nyobain Template HTML")
}

func TestSimpleHTMLEmbed(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090", nil)
	recorder := httptest.NewRecorder()

	SimpleHTMLEmbed(recorder, request)

	body, _ := io.ReadAll(recorder.Body)

	fmt.Println(string(body))
}
