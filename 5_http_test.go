package go_web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
	http memiliki testing sendiri, jadi ga perlu buka tab/postman lagi
*/

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello world")
}

func TestHttpHandler(t *testing.T) {
	// Untuk membuat request
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello", nil)

	// Untuk menangkap response yang dihasilkan
	recorder := httptest.NewRecorder()

	HelloHandler(recorder, request)

	response := recorder.Result()

	// membaca semua isi nya
	body, _ := io.ReadAll(response.Body)

	// konversi ke string/struct
	bodyString := string(body)

	fmt.Println(bodyString)
}
