package go_web

import (
	"fmt"
	"net/http"
	"testing"
)

func TestStatusRequest(t *testing.T) {

	var handler http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, r.Method)   // -> check method
		fmt.Fprint(w, r.URL.Path) // -> url path
	}

	// create server
	server := http.Server{
		Addr:    "localhost:8090",
		Handler: handler,
	}

	// run server
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
