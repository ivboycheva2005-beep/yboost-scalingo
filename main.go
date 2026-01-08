package main

import (
    "net/http"
    "os"
    "html/template"
    "log"
    "strings"
)

// Handle homepage -> index.html
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("template/index.html")
	if err != nil {
		log.Println("Template error:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	value := os.Getenv("NouvelleVariable")
    if value == "" {
	    value = "(NouvelleVariable is not set)"
    }

	if err := tmpl.Execute(w, value); err != nil {
		log.Println("Template execute error:", err)
	}
}

func main() {
	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        tmpl, err := template.ParseFiles("template/form.html")
        if err != nil {
            log.Println("Template form error:", err)
            http.Error(w, "Server error", http.StatusInternalServerError)
            return
        }
        _ = tmpl.Execute(w, nil)

    case http.MethodPost:
        if err := r.ParseForm(); err != nil {
            http.Error(w, "Bad request", http.StatusBadRequest)
            return
        }
        name := strings.TrimSpace(r.FormValue("name"))
        if name == "" {
            http.Redirect(w, r, "/hello", http.StatusSeeOther)
            return
        }
        http.Redirect(w, r, "/hello/"+name, http.StatusSeeOther)

    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
    })

	http.HandleFunc("/hello/", func(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    name := strings.TrimPrefix(r.URL.Path, "/hello/")
    name = strings.TrimSpace(name)
    if name == "" {
        http.Redirect(w, r, "/hello", http.StatusSeeOther)
        return
    }

    tmpl, err := template.ParseFiles("template/hello.html")
    if err != nil {
        log.Println("Template hello error:", err)
        http.Error(w, "Server error", http.StatusInternalServerError)
        return
    }
    _ = tmpl.Execute(w, struct{ Name string }{Name: name})
  })



	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" 
	}

	log.Println("Server started on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
