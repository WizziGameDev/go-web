package go_web

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

/*
	Melakukan inject .(name) di gohtml dengan variable data tertentu
*/

func TemplateDataMap(w http.ResponseWriter, r *http.Request) {
	t := template.Must(template.ParseFiles("templates/name.gohtml"))
	t.ExecuteTemplate(w, "name.gohtml", map[string]interface{}{
		"Title": "Hello World",
		"Name":  "Bob",
		"Address": map[string]interface{}{
			"Street": "123 Street",
		},
	})
}

func TestTemplateDataMap(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090", nil)
	recorder := httptest.NewRecorder()

	TemplateDataMap(recorder, request)

	result := recorder.Result()
	body, _ := io.ReadAll(result.Body)

	fmt.Println(string(body))
}

// Struct
type Address struct {
	Street string
}

type Page struct {
	Title   string
	Name    string
	Address Address
}

func TemplateDataStruct(w http.ResponseWriter, r *http.Request) {
	must := template.Must(template.ParseFiles("templates/name.gohtml"))
	must.ExecuteTemplate(w, "name.gohtml", Page{
		Title: "Hello World",
		Name:  "Bob",
		Address: Address{
			Street: "123 Street",
		},
	})
}

func TestTemplateDataStruct(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://localhost:8090", nil)
	recorder := httptest.NewRecorder()

	TemplateDataStruct(recorder, request)

	result := recorder.Result()
	body, _ := io.ReadAll(result.Body)

	fmt.Println(string(body))
}
