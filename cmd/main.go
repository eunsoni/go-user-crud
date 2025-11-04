package main

import (
	"fmt"
	"net/http"

	"go-crud-app/internal/database"
	"go-crud-app/internal/handlers"
)

func main() {
	fmt.Println("Go CRUD App!")

	// MongoDB 연결 (명시적 호출)
	if err := database.Connect(); err != nil {
		fmt.Println("DB connect error:", err)
		return
	}
	defer database.Disconnect()

	// 라우팅 설정
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetUsers(w, r)
		case "POST":
			handlers.CreateUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			handlers.GetUserById(w, r)
		case "PUT":
			handlers.UpdateUser(w, r)
		case "DELETE":
			handlers.DeleteUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Go CRUD App!")
	})

	fmt.Printf("Starting server at port 8080\n")
	http.ListenAndServe(":8080", nil)

}
