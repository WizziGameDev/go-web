package go_web

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func ResponseStatusCode(writer http.ResponseWriter, request *http.Request) {
	result := request.URL.Query().Get("name")

	if result == "" {
		writer.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(writer, "Error must be not empty name")
	} else {
		writer.WriteHeader(http.StatusOK)
		fmt.Fprintf(writer, "Status OK with name %s", result)
	}
}

func TestResponseStatusCode(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello?name=adam", nil)
	recorder := httptest.NewRecorder()

	ResponseStatusCode(recorder, request)

	// Gunakan Result() dlu untuk hasil response akhir
	response := recorder.Result()
	body, _ := io.ReadAll(response.Body)

	fmt.Println(response.StatusCode)
	fmt.Println(response.Status)
	fmt.Println(string(body))
}
