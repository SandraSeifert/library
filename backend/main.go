package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func booksHandler(w http.ResponseWriter, r *http.Request) {
	books := []Book{
		{Title: "KI Genesis", ISBN: "9783689320089", Owned: true,
			Authors: []Author{{"Henry Kissinger"}, {"Eric Schmidt"}, {"Craig Mundie"}}},
		{Title: "Disruption", ISBN: "9783421070562", Read: true,
			Authors: []Author{{"Jannis Brühl"}}},
		{Title: "Testbuch ohne ISBN", Owned: true, Authors: []Author{}},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(books); err != nil {
		http.Error(w, "Fehler beim Kodieren", http.StatusInternalServerError)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /books", booksHandler)

	addr := ":8080"
	log.Printf("Server läuft auf %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
