package go_web

import (
	"html/template"
	"net/http"
	"testing"
)

/*
	Secara default template udah ada auto escape, namun jika ingin non aktifkan bisa pakai
	- template.HTML
	- template.CSS
	- template.JS

	Rentan terhadap XSS

*/

func IgnoreAutoEscape(w http.ResponseWriter, req *http.Request) {
	must := template.Must(template.ParseFiles("templates/name.gohtml"))
	must.ExecuteTemplate(w, "name.gohtml", map[string]interface{}{
		"Title": "Hello World",
		"Name":  "Bob",
		"Address": map[string]interface{}{
			"Street": template.HTML("<p>123 Street</p>"), // non aktifkan escape
		},
	})
}

func TestIgnoreAutoEscape(t *testing.T) {

	server := http.Server{
		Addr:    "localhost:8090",
		Handler: http.HandlerFunc(IgnoreAutoEscape),
	}

	err := server.ListenAndServe()

	if err != nil {
		t.Fatal(err)
	}
}
