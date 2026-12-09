package server

import (
	"artProject/decoder"
	"fmt"
	"html/template"
	"net/http"
)

func Start() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/decoder", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		encoded := r.FormValue("encoded")
		art, code := decoder.Decoder(encoded)

		if code != 0 {
			http.Error(w, "Error", http.StatusBadRequest)
			return
		}

		page, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "Could not load page", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		err = page.Execute(w, art)
		if err != nil {
			fmt.Println(err)
		}
	})

	fmt.Println("Server running on: 8080")
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		page, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "Could not load page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page.Execute(w, nil)
		if err != nil {
			fmt.Println(err)
		}
	})

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}
