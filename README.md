# Golang Web Development Guide

## Deskripsi
Repository ini berisi kumpulan contoh kode untuk belajar pengembangan web menggunakan Go (Golang) dengan package `net/http` bawaan. Tidak memerlukan framework eksternal karena Go sudah menyediakan semua yang dibutuhkan untuk membuat web server.

## Daftar Materi

### 1. **Basic Server** (`TestConServer`)
Membuat server HTTP sederhana dengan konfigurasi minimal.

```go
server := http.Server{
    Addr: "localhost:8090",
}
server.ListenAndServe()
```

**Konsep:** Server dasar yang menjalankan pada port 8090

---

### 2. **Handler Function** (`TestHandlerFunc`)
Membuat handler function untuk menangani HTTP request dan response.

```go
var handler http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello World")
}
```

**Konsep:** Satu handler untuk menangani semua request

---

### 3. **ServeMux - Multiple Handlers** (`TestServeMux`)
Menggunakan `http.NewServeMux()` untuk membuat multiple handler dengan routing berbeda.

```go
mux := http.NewServeMux()
mux.HandleFunc("/", homeHandler)
mux.HandleFunc("/hi", hiHandler)
mux.HandleFunc("/files/", filesHandler)
```

**Konsep:** Router untuk menangani multiple endpoint dengan path yang berbeda

---

### 4. **Request Information** (`TestStatusRequest`)
Mengakses informasi dari HTTP request seperti method dan URL path.

```go
fmt.Fprint(w, r.Method)   // GET, POST, etc.
fmt.Fprint(w, r.URL.Path) // /path/to/resource
```

**Konsep:** Mendapatkan detail request dari client

---

### 5. **HTTP Testing** (`TestHttpHandler`)
Testing HTTP handler menggunakan `httptest` package tanpa perlu browser atau Postman.

```go
request := httptest.NewRequest(http.MethodGet, "http://localhost:8090/hello", nil)
recorder := httptest.NewRecorder()
```

**Konsep:** Unit testing untuk HTTP handler

---

### 6. **Query Parameters** (`TestParamUrl`, `TestMultiParam`, `TestMultiValueParam`)

#### Single Parameter
```go
name := request.URL.Query().Get("name")
// URL: /hello?name=adam
```

#### Multiple Parameters
```go
firstname := request.URL.Query().Get("firstname")
lastname := request.URL.Query().Get("lastname")
// URL: /hello?firstname=budi&lastname=anduk
```

#### Multiple Values (Same Key)
```go
query := request.URL.Query()
values := query["name"]
// URL: /hello?name=adam&name=budi
```

**Konsep:** Menangani parameter dari URL query string

---

### 7. **HTTP Headers** (`TestGetHeader`)
Membaca dan menulis HTTP headers untuk request dan response.

```go
// Membaca header dari request
contentType := request.Header.Get("content-type")

// Menambah header ke response
response.Header().Add("custom-header", "value")
```

**Konsep:** Manipulasi HTTP headers (case-insensitive)

---

### 8. **Form Data** (`TestFormPost`)
Menangani data form dari POST request.

```go
err := request.ParseForm()
firstname := request.PostForm.Get("firstname")

// Atau langsung tanpa ParseForm()
firstname := request.PostFormValue("firstname")
```

**Headers Required:** `Content-Type: application/x-www-form-urlencoded`

**Konsep:** Memproses form data dari client

---

### 9. **HTTP Status Code** (`TestResponseStatusCode`)
Mengatur HTTP status code pada response.

```go
if name == "" {
    writer.WriteHeader(http.StatusBadRequest)
    fmt.Fprintln(writer, "Error: name required")
} else {
    writer.WriteHeader(http.StatusOK)
    fmt.Fprintf(writer, "Hello %s", name)
}
```

**Konsep:** Memberikan status code yang sesuai untuk response

---

### 10. **Cookies** (`TestCookie`, `TestCookieWithServer`)

#### Set Cookie
```go
cookie := &http.Cookie{
    Name:    "X-API-USER",
    Value:   "username",
    Path:    "/",
    Expires: time.Now().Add(10 * time.Minute),
}
http.SetCookie(writer, cookie)
```

#### Get Cookie
```go
cookie, err := request.Cookie("X-API-USER")
if err == nil {
    username := cookie.Value
}
```

**Konsep:** Session management menggunakan cookies

---

### 11. **Static Files** (`TestFileResourceWithEmbed`)
Melayani file static menggunakan embed filesystem.

```go
//go:embed resources
var resource embed.FS

dir, _ := fs.Sub(resource, "resources")
fileServer := http.FileServer(http.FS(dir))
mux.Handle("/static/", http.StripPrefix("/static", fileServer))
```

**Konsep:** Serving static files (CSS, JS, images) dengan embed

---

### 12. **Serve File** (`TestDinamisServeFile`, `TestServeFileEmbed`)

#### Regular File Serving
```go
http.ServeFile(w, r, "./resources/index.html")
```

#### Embed File Serving
```go
//go:embed resources
var resourcesEmbed embed.FS

http.ServeFileFS(writer, request, resourcesEmbed, "resources/index.html")
```

**Konsep:** Dynamic file serving berdasarkan kondisi tertentu

---

### 13. **HTML Templates** (`TestSimpleHTMLFile`, `TestSimpleHTMLDirectory`, `TestSimpleHTMLEmbed`)

#### Parse Single File
```go
t := template.Must(template.ParseFiles("templates/simple.gohtml"))
t.ExecuteTemplate(writer, "simple.gohtml", "Data")
```

#### Parse Directory Pattern
```go
t := template.Must(template.ParseGlob("templates/*.gohtml"))
```

#### Parse Embed Files
```go
//go:embed templates/*.gohtml
var result embed.FS

t := template.Must(template.ParseFS(result, "templates/*.gohtml"))
```

**Konsep:** Rendering HTML templates dengan data dynamic

---

### 14. **Template Data** (`TestTemplateDataMap`, `TestTemplateDataStruct`)

#### Using Map
```go
data := map[string]interface{}{
    "Title": "Hello World",
    "Name":  "Bob",
    "Address": map[string]interface{}{
        "Street": "123 Street",
    },
}
t.ExecuteTemplate(w, "template.gohtml", data)
```

#### Using Struct
```go
type Page struct {
    Title   string
    Name    string
    Address Address
}

data := Page{Title: "Hello", Name: "Bob"}
t.ExecuteTemplate(w, "template.gohtml", data)
```

**Template Usage:** `{{.Title}}`, `{{.Name}}`, `{{.Address.Street}}`

---

### 15. **Auto Escape** (`TestIgnoreAutoEscape`)
Menonaktifkan auto-escape HTML untuk mencegah XSS.

```go
data := map[string]interface{}{
    "Content": template.HTML("<p>Raw HTML</p>"),
}
```

**⚠️ Peringatan:** Rentan terhadap XSS attacks

---

### 16. **HTTP Redirect** (`TestRedirect`)
Melakukan redirect dari satu URL ke URL lain.

```go
http.Redirect(writer, request, "/new-url", http.StatusTemporaryRedirect)
```

**Status Codes:**
- `StatusTemporaryRedirect` (307)
- `StatusPermanentRedirect` (308)
- `StatusFound` (302)

---

### 17. **File Upload** (`TestUploadForm`)
Menangani upload file dari form HTML.

```go
// Parse multipart form dengan max size
err := req.ParseMultipartForm(32 << 20) // 32MB

// Ambil file
file, header, err := req.FormFile("file")

// Simpan file
destination, err := os.Create("./resources/" + header.Filename)
io.Copy(destination, file)
```

**HTML Form Requirements:**
- `method="post"`
- `enctype="multipart/form-data"`

---

### 18. **File Download** (`TestDownloadFile`)
Memaksa browser untuk download file.

```go
writer.Header().Add("Content-Disposition", "attachment; filename=\""+filename+"\"")
http.ServeFile(writer, request, "./path/to/file")
```

**Konsep:** Force download tanpa preview di browser

---

### 19. **Middleware** (`TestMiddleware`)
Implementasi middleware pattern untuk logging dan error handling.

```go
type logMiddleware struct {
    Handler http.Handler
}

func (middleware logMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
    defer func() {
        if err := recover(); err != nil {
            writer.WriteHeader(http.StatusInternalServerError)
            fmt.Fprintf(writer, "Internal Server Error: %s", err)
        }
    }()
    
    fmt.Println("Before Handler")
    middleware.Handler.ServeHTTP(writer, request)
    fmt.Println("After Handler")
}
```

**Flow:** Request → Middleware → Handler → Middleware → Response

---

## Cara Menjalankan

1. Clone repository ini
2. Masuk ke direktori project
3. Jalankan test yang diinginkan:
   ```bash
   go test -v -run TestNamaFunction
   ```
4. Untuk server yang perlu diakses browser, buka `http://localhost:8090`

## Struktur File

```
go_web/
├── resources/          # Static files dan upload destination
├── templates/          # HTML template files
├── *.go               # Test files untuk setiap materi
└── README.md          # Dokumentasi ini
```

## Teknologi

- **Go** 1.x+
- **Package:** `net/http` (built-in)
- **Testing:** `net/http/httptest`
- **Template:** `html/template`
- **Embed:** `embed` (Go 1.16+)

## Catatan Penting

- Semua server berjalan di `localhost:8090`
- Gunakan `Ctrl+C` untuk menghentikan server
- File upload disimpan di direktori `resources/`
- Template file menggunakan ekstensi `.gohtml`
- Middleware berfungsi sebagai interceptor untuk request/response