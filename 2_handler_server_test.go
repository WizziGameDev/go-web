package go_web

import (
	"fmt"
	"net/http"
	"testing"
)

func TestHandlerFunc(t *testing.T) {
	// 1 handler saja
	var handler http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World")
	}

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: handler,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
