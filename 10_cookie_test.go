package go_web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

/*
	cookie akan di generate di server dan disimpan di web browser client, jadi ketika
	sudah melakukan login akan langsung sudah login tanpa perlu login ulang
*/

// set cookie
func SetCookie(writer http.ResponseWriter, request *http.Request) {
	cookie := new(http.Cookie)
	cookie.Name = "X-API-USER"
	cookie.Value = request.URL.Query().Get("name")
	cookie.Path = "/"
	cookie.Expires = time.Now().Add(10 * time.Minute) // cookie akan expire selama 10 menit setelah pembuatan cookie

	http.SetCookie(writer, cookie)

	// cara lain menambahkan cookie
	h := http.Cookie{
		Name:  "X-API-USERID",
		Value: request.URL.Query().Get("id"),
	}
	http.SetCookie(writer, &h)

	fmt.Fprint(writer, "Successfully Set Cookie")
}

func GetCookie(writer http.ResponseWriter, request *http.Request) {
	cookie, err := request.Cookie("X-API-USER")

	if err != nil {
		err := http.ErrNoCookie.Error()
		fmt.Fprintln(writer, "Couldn't get cookie status: "+err)
	} else {
		name := cookie.Value
		fmt.Fprintln(writer, "Hello with cookie", name)
	}
}

func TestCookieWithServer(t *testing.T) {

	mux := http.NewServeMux()
	mux.HandleFunc("/set-cookie", SetCookie)
	mux.HandleFunc("/get-cookie", GetCookie)

	server := &http.Server{
		Addr:    "localhost:8090",
		Handler: mux,
	}

	err := server.ListenAndServe()

	if err != nil {
		panic(err)
	}
}

func TestCookie(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost8090/", nil)

	// untuk testing (AddCookie)
	request.AddCookie(&http.Cookie{
		Name:  "X-API-USER",
		Value: "Budi",
	})

	recorder := httptest.NewRecorder()

	GetCookie(recorder, request)

	body, _ := io.ReadAll(recorder.Body)
	fmt.Println(string(body))
}
