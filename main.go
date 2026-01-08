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

	if err := tmpl.Execute(w, nil); err != nil {
		log.Println("Template execute error:", err)
	}
}

func main() {
	// Routes
	http.HandleFunc("/", homeHandler)

	// Static files
	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	// PORT for Scalingo
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // local
	}

	log.Println("Server started on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
