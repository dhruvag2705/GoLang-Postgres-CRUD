package main

import (
	"database/sql" 		//for database
	"encoding/json"		//json understanding
	"fmt"
	"log"
	"net/http"			

	_ "github.com/lib/pq"	//psql driver
)

var db *sql.DB

type user struct {			//user data looks
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// CONNECTION FOR POSTGRE
func main() {
	// connect to PostgreSQL
	var err error
	db, err = sql.Open("postgres", "postgres://postgres:Dhruva%4027@localhost:5432/usersdb?sslmode=disable") // connects to database
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "API is running 🚀")
	})
	http.HandleFunc("/users", usersHandler) // create, list
	http.HandleFunc("/users/", userHandler) // get, update, delete

	fmt.Println("Server running at http://localhost:8080")		//HTTP server runs on this
	log.Fatal(http.ListenAndServe(":8080", nil))
}
func usersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var u user
		_ = json.NewDecoder(r.Body).Decode(&u)
		err := db.QueryRow("INSERT INTO users(name,email) VALUES($1,$2) RETURNING id", u.Name, u.Email).Scan(&u.ID)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		json.NewEncoder(w).Encode(u)
		return
	}

	if r.Method == "GET" {
		rows, _ := db.Query("SELECT id,name,email FROM users")
		defer rows.Close()
		var users []user
		for rows.Next() {
			var u user
			rows.Scan(&u.ID, &u.Name, &u.Email)
			users = append(users, u)
		}
		json.NewEncoder(w).Encode(users)
	}
}
func userHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/users/"):]
	if r.Method == "GET" {
		var u user
		err := db.QueryRow("SELECT id, name, email FROM users WHERE id=$1", id).Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			http.Error(w, "Not found", 404)
			return
		}
		json.NewEncoder(w).Encode(u)
	}

	if r.Method == "PUT" {
		var u user
		_ = json.NewDecoder(r.Body).Decode(&u)
		_, err := db.Exec("UPDATE users SET name=$1, email=$2 WHERE id=$3", u.Name, u.Email, id)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		fmt.Fprint(w, "Updated")
	}

	if r.Method == "DELETE" {
		_, err := db.Exec("DELETE FROM users WHERE id=$1", id)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		fmt.Fprint(w, "Deleted")
	}

}
