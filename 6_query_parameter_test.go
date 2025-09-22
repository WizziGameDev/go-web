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
	Query parameter dengan skema ?nama=value
*/

func SayHello(writer http.ResponseWriter, request *http.Request) {
	// mengambil key name
	name := request.URL.Query().Get("name")
	if name == "" {
		fmt.Fprint(writer, "Hello")
	} else {
		fmt.Fprintf(writer, "Hello %s", name)
	}
}

func TestParamUrl(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello?name=adam", nil)
	recorder := httptest.NewRecorder()

	SayHello(recorder, request)

	result := recorder.Result()
	body, _ := io.ReadAll(result.Body)

	fmt.Println(string(body))
}

// Multi query param
func MultiParam(writer http.ResponseWriter, request *http.Request) {
	firstname := request.URL.Query().Get("firstname")
	lastname := request.URL.Query().Get("lastname")

	fmt.Fprintf(writer, "%s, %s", firstname, lastname)
}

func TestMultiParam(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello?firstname=budi&lastname=anduk", nil)
	recorder := httptest.NewRecorder()

	MultiParam(recorder, request)
	result := recorder.Result()
	body, _ := io.ReadAll(result.Body)

	fmt.Println(string(body))
}

/*
	Kalau pakai Get() akan mendapatkan 1 value saja
	Pakai cara berikut untuk multi value param dengan penamaan key yang sama
*/

func MultiValueParam(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	value := query["name"]

	fmt.Fprint(writer, strings.Join(value, " "))
}

func TestMultiValueParam(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello?name=adam&name=budi", nil)
	recorder := httptest.NewRecorder()

	MultiValueParam(recorder, request)
	result := recorder.Result()

	body, _ := io.ReadAll(result.Body)
	fmt.Println(string(body))
}
