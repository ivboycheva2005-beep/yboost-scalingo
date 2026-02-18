package main

import (
    "net/http"
    "os"
    "html/template"
    "log"
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
    "net/url"

)

type Note struct {
    ID    int
    Title string
}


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

	err = tmpl.Execute(w, nil)
    if err != nil {
       log.Println(err)
    }
}

func main() {
    raw := os.Getenv("DATABASE_URL")
    u, _ := url.Parse(raw)

    user := u.User.Username()
    pass, _ := u.User.Password()

    dsn := user + ":" + pass + "@tcp(" + u.Host + ")/" + u.Path[1:] + "?parseTime=true"
    db, err := sql.Open("mysql", dsn)


    query := `
    CREATE TABLE IF NOT EXISTS notes (
        id INT AUTO_INCREMENT PRIMARY KEY,
        title VARCHAR(255)
    )
    `

    _, err = db.Exec(query)
    if err != nil {
        log.Fatal(err)
    }

	http.HandleFunc("/", homeHandler)

    notesTmpl, err := template.ParseFiles("template/notes.html")
    if err != nil {
        log.Fatal(err)
    }

    http.HandleFunc("/notes", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            r.ParseForm()
            title := r.FormValue("title")
            if title != "" {
                db.Exec("INSERT INTO notes (title) VALUES (?)", title)
            }
            http.Redirect(w, r, "/notes", http.StatusSeeOther)
            return
        }

        rows, err := db.Query("SELECT id, title FROM notes ORDER BY id DESC")
        if err != nil {
            http.Error(w, "DB error", 500)
            return
        }
        defer rows.Close()

        var notes []Note
        for rows.Next() {
            var n Note
            rows.Scan(&n.ID, &n.Title)
            notes = append(notes, n)
        }

        notesTmpl.Execute(w, notes)
    })

    http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", 405)
            return
        }

        r.ParseForm()
        id := r.FormValue("id")

        db.Exec("DELETE FROM notes WHERE id = ?", id)

        http.Redirect(w, r, "/notes", http.StatusSeeOther)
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
