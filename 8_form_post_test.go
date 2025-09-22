package go_web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

/*
	Pertama gunakan ParseForm() apakah body nya bisa di parsing atau tidak, jika bisa
	selanjutnya pakai PostForm untuk mendapatkan nilai value nya
	CRUD function untuk PostForm

	Ada cara lain tanpa explisit parsing dengan menggunakan
	PostFormValue("name_key") -> langsung, tanpa perlu ParseForm() secara explisit/manual
*/

func FormPost(writer http.ResponseWriter, request *http.Request) {

	// Cek apakah bisa di parsing gak body nya
	err := request.ParseForm()
	if err != nil {
		panic(err)
	}

	getFirstname := request.PostForm.Get("firstname")
	getLastname := request.PostForm.Get("lastname")

	fmt.Fprintf(writer, "Hello %s %s", getFirstname, getLastname)
}

func TestFormPost(t *testing.T) {
	// Pakai format kayak param ya untuk buat form
	requestBody := strings.NewReader("firstname=Budi&lastname=Anduk")

	request := httptest.NewRequest(http.MethodPost, "http://localhost:8090", requestBody)
	request.Header.Add("Content-Type", "application/x-www-form-urlencoded") // wajib pakai ini untuk form
	recorder := httptest.NewRecorder()

	FormPost(recorder, request)

	result := recorder.Result()
	body, _ := io.ReadAll(result.Body)

	fmt.Println(string(body))
}
