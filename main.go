package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
)

func ShortenURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Only POST ALLOWED", http.StatusMethodNotAllowed)
		return
	}
	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.URL == "" {
		http.Error(w, "Invalid Request Handler", http.StatusBadRequest)
		return
	}
	key := generateKey()
	URLstore[key] = req.URL
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"short_url": "http://localhost:4040/" + key,
	})

}
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
}

type ShortenRequest struct {
	URL string `json:"url"`
}

func generateKey() string {
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

var URLstore = make(map[string]string)

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Path[1:]

	longUrl, exists := URLstore[key]
	if !exists {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, longUrl, http.StatusFound)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", ShortenURL)
	log.Print("Starting Server on :4040")
	mux.HandleFunc("/", RedirectHandler)
	ServerError := http.ListenAndServe(":4040", mux)
	log.Fatal(ServerError)
}
