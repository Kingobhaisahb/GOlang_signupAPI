package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_"github.com/go-sql-driver/mysql"
)

type User struct{
	Email string `json:"email"`
	Password string `json:"password"`
}

var db*sql.DB

func signupHandler(w http.ResponseWriter, r *http.Request){
	var user User
	
	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil{
		fmt.Fprintln(w, "Invalid Input")
		return
	}

	query := "INSERT INTO USERS (email,password) VALUES (?,?)"
	_, err = db.Exec(query , user.Email , user.Password)

	if user.Email == "" || user.Password == "" {
	fmt.Fprintln(w, "Email and Password required")
	return
}

	if err != nil{
		fmt.Fprintln(w,"trouble putting data into the table")
		return
	}

	fmt.Fprintln(w,"Data entered successfully")
}

func main() {
	var err error

	db, err = sql.Open("mysql", "root:YOUR_PASSWORD@tcp(127.0.0.1:3306)/golang_db")

	if err != nil {
		fmt.Println("DB connection error:", err)
		return
	}

	fmt.Println("Connected to DB")

	http.HandleFunc("/signup", signupHandler)

	fmt.Println("Server running on port 8080...")
	http.ListenAndServe(":8080", nil)
}

