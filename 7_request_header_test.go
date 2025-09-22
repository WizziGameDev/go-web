package go_web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
	Tidak case sensitive, toleran terhadap huruf besar dan kesil
*/

func GetHeader(request *http.Request, response http.ResponseWriter) {
	// ambil content type di request (client request)
	getHeaderFromRequest := request.Header.Get("content-type")

	// membuat header baru, di header nya (server response)
	response.Header().Add("wizzking", "broo")

	// print biasa di view web nya
	fmt.Fprint(response, getHeaderFromRequest)
}

func TestGetHeader(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello", nil)

	// Header from request (client request)
	request.Header.Set("content-type", "application/json")
	recorder := httptest.NewRecorder()

	GetHeader(request, recorder)

	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)

	// header in web (server header response)
	wizz := recorder.Result().Header.Get("wizzking")
	fmt.Println(wizz)

	// value form return response
	fmt.Println(string(body))
}
