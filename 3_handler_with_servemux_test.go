package go_web

import (
	"fmt"
	"net/http"
	"testing"
)

/*
	Dengan NewServeMux kita bisa membuat banyak HandlerFunc/HandleFunc, bisa dikatakan didalamnya
	ServeMux itu terdiri banyak HandlerFunc/HandleFunc
*/

func TestServeMux(t *testing.T) {

	// Membuat mux
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello World")
	})

	mux.HandleFunc("/hi", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hi Bro")
	})

	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello files")
	})

	mux.HandleFunc("/files/images/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hi images")
	})

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
