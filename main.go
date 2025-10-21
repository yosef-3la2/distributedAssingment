package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
)

const usersDir = "users_saved"

var (
	NUM_OF_FILES int
	nextID       int
)

func init() {
	if _, err := os.Stat(usersDir); os.IsNotExist(err) {
		os.Mkdir(usersDir, os.ModePerm)
	}

	files, err := ioutil.ReadDir(usersDir)
	if err == nil {
		NUM_OF_FILES = len(files)
	}
	nextID = NUM_OF_FILES
}

type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
	State  string `json:"state"`
	Zip    string `json:"zip"`
}

type User struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Age     int     `json:"age"`
	Address Address `json:"address"`
}

func AddUser(u User) (User, error) {
	if u.ID != 0 {
		return User{}, errors.New("new User must not include id or it must be set to zero")
	}

	u.ID = nextID + 1
	nextID++

	//create the file named as "u.ID".txt
	fileName := fmt.Sprintf("%s/%d.txt", usersDir, u.ID)
	f, err := os.Create(fileName)
	if err != nil {
		return User{}, err
	}
	defer f.Close()

	data, err := json.Marshal(u)
	if err != nil {
		return User{}, err
	}

	_, err = f.WriteString(string(data))
	if err != nil {
		return User{}, err
	}

	return u, nil
}

func GetUserByID(id int) (User, error) {
	fileName := fmt.Sprintf("%s/%d.txt", usersDir, id)



	data, err := ioutil.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return User{}, fmt.Errorf("user with ID '%v' not found", id)
		}
		return User{}, err
	}

	var u User
	err = json.Unmarshal(data, &u)
	if err != nil {
		return User{}, err
	}

	return u, nil
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userByIDHandler)
	
	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"message": "Welcome to User Management API",
		"endpoints": "GET /users, POST /users, GET /users/{id}",
	}
	json.NewEncoder(w).Encode(response)
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	switch r.Method {
	case "GET":
		response := map[string]interface{}{
			"total_users": NUM_OF_FILES,
			"message": "Use GET /users/{id} to get specific user",
		}
		json.NewEncoder(w).Encode(response)
		
	case "POST":
		// Add new user
		var user User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		
		newUser, err := AddUser(user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newUser)
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func userByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	path := r.URL.Path
	idStr := path[len("/users/"):]
	
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	
	user, err := GetUserByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	
	json.NewEncoder(w).Encode(user)
}
