package main

import (
	"encoding/json"
	"net/http"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func Home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("API is running"))
}

func GetUser(w http.ResponseWriter, r *http.Request) {

	user := User{
		ID:   1,
		Name: "Türker",
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(user)
}

func main() {
	http.HandleFunc("/", Home)
	http.HandleFunc("/user", GetUser)
	http.ListenAndServe(":8080", nil)
}