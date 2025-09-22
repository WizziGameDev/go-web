package go_web

import (
	"net/http"
	"testing"
)

/*
	Gak perlu pakai package luar udah ada dari golang nya, dari pembuatan server, maupun http nya
*/

func TestConServer(t *testing.T) {

	// membuat server
	server := http.Server{
		Addr: "localhost:8090",
	}

	err := server.ListenAndServe() // menjalankan server
	if err != nil {
		panic(err)
	}
}
