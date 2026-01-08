package main

import (
    "html/template"
	"log"
	"net/http"
	"os"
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

	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" 
	}

	log.Println("Server started on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
