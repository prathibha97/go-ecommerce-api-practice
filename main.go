package main

import (
	"encoding/json"
	"log"
	"net/http"
	"uuid"
)

type server struct {
	addr string
}

func (s *server) getUserListHandler(w http.ResponseWriter, r *http.Request) {
	userList := []User{}

	for _, user := range users {
		userList = append(userList, user)
	}

	writeJSON(w, http.StatusOK, userList)
}

func (s *server) createUserHandler(w http.ResponseWriter, r *http.Request) {

	var req CreateUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if string(req.Name) == "" {
		http.Error(w, "Name is required!", http.StatusBadRequest)
		return
	}

	// add new user
	newID := uuid.New().String()
	newUser := User{
		ID:   newID,
		Name: req.Name,
	}

	users[newID] = newUser

	writeJSON(w, http.StatusCreated, newUser)
}

func (s *server) getUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	foundUser, exisits := users[id]
	if !exisits {
		http.Error(w, "User not found!", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, foundUser)
}

func main() {
	svr := &server{
		addr: ":8080",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", svr.getUserListHandler)
	mux.HandleFunc("POST /users", svr.createUserHandler)
	mux.HandleFunc("GET /users/{id}", svr.getUserHandler)

	log.Println("Server is listening")

	err := http.ListenAndServe(svr.addr, mux)
	if err != nil {
		log.Fatal()
	}
}
