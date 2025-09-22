package go_web

import (
	"fmt"
	"net/http"
	"testing"
)

/*
	Di golang tidak ada yang namannya middleware, jadi kita akan membuat seakan
	akan memiliki middleware
	Alur: request -> middleware -> logic/handlerFunc -> middleware -> response
*/

type logMiddleware struct {
	Handler http.Handler
}

// middleware yang mana request -> middleware
func (middleware logMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {

	// Recover ketika panic/error
	defer func() {
		err := recover()
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(writer, "Internal Server Error: %s", err)
		}
	}()

	fmt.Println("Before logMiddleware")

	middleware.Handler.ServeHTTP(writer, request)

	fmt.Println("After logMiddleware")
}

func TestMiddleware(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Println("Handler execute")
		fmt.Fprint(writer, "Hello Middleware")
	})

	mux.HandleFunc("/panic", func(writer http.ResponseWriter, request *http.Request) {
		fmt.Println("Panic execute")
		fmt.Fprint(writer, "Hello Panic")
		panic("Ups")
	})

	logMiddleware := &logMiddleware{
		Handler: mux,
	}

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: logMiddleware,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}
