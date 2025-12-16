package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
)

type Movie struct {
	ID       string    `json:"id"`
	ISBN     int       `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

var movies []Movie

// GET /movies - সব মুভি দেখানো
func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

// POST /movies - নতুন মুভি তৈরি
func createMovie(w http.ResponseWriter, r *http.Request) {
	var movie Movie
	if err := json.NewDecoder(r.Body).Decode(&movie); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	movie.ID = strconv.Itoa(rand.Intn(1000000))
	movies = append(movies, movie)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(movie)
}

// GET /movies/{id} - একটি মুভি দেখানো
func getMovieByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/movies/")
	if id == "" {
		http.Error(w, "Missing movie ID", http.StatusBadRequest)
		return
	}

	for _, movie := range movies {
		if movie.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
	http.Error(w, "Movie not found", http.StatusNotFound)
}

// PUT /movies/{id} - মুভি আপডেট
func updateMovieByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/movies/")
	if id == "" {
		http.Error(w, "Missing movie ID", http.StatusBadRequest)
		return
	}

	for i, movie := range movies {
		if movie.ID == id {
			// পুরানোটি মুছে নতুনটি যোগ করা
			movies = append(movies[:i], movies[i+1:]...)

			var updatedMovie Movie
			if err := json.NewDecoder(r.Body).Decode(&updatedMovie); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			updatedMovie.ID = id
			movies = append(movies, updatedMovie)

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedMovie)
			return
		}
	}
	http.Error(w, "Movie not found", http.StatusNotFound)
}

// DELETE /movies/{id} - মুভি ডিলিট
func deleteMovieByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/movies/")
	if id == "" {
		http.Error(w, "Missing movie ID", http.StatusBadRequest)
		return
	}

	for i, movie := range movies {
		if movie.ID == id {
			movies = append(movies[:i], movies[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Movie not found", http.StatusNotFound)
}

func main() {
	// ডিফল্ট ডাটা
	movies = append(movies,
		Movie{ID: "1", ISBN: 438227, Title: "Movie 1", Director: &Director{FirstName: "John", LastName: "Doe"}},
		Movie{ID: "2", ISBN: 45445, Title: "Movie 2", Director: &Director{FirstName: "Steve", LastName: "Smith"}},
	)

	// অ্যাডভান্সড রুটিং: মেথড অনুযায়ী আলাদা হ্যান্ডলার
	http.HandleFunc("GET /movies", getMovies)    // GET  /movies
	http.HandleFunc("POST /movies", createMovie) // POST /movies

	http.HandleFunc("GET /movies/", getMovieByID)       // GET    /movies/{id}
	http.HandleFunc("PUT /movies/", updateMovieByID)    // PUT    /movies/{id}
	http.HandleFunc("DELETE /movies/", deleteMovieByID) // DELETE /movies/{id}

	fmt.Println("Server starting at http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
