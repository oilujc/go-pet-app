package main

import (
	"database/sql"
	"net/http"
	"text/template"	
	"fmt"
	_"github.com/go-sql-driver/mysql"
)

type Pet struct {
	Id int
	Name string
	PetType string
}

var templates = template.Must(template.ParseGlob("templates/*"))

func dbConn() (db *sql.DB) {
	conn, err := sql.Open("mysql", "root:asdw1235@tcp(127.0.0.1:3306)/petdb")
	if err != nil {
		panic(err.Error())
	}
	return conn
}


func main() {

	http.HandleFunc("/", home)
	http.HandleFunc("/create", create)
	http.HandleFunc("/edit/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			edit(w, r)
		} else if r.Method == "POST" {
			edit(w, r)
		}
	})
	http.HandleFunc("/delete/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			delete(w, r)
		} else if r.Method == "POST" {
			deletePost(w, r)
		}
	})

	fmt.Println("Server starting at :8080")
	http.ListenAndServe(":8080", nil)
}

func home(w http.ResponseWriter, r *http.Request) {


	db := dbConn()

	selDB, err := db.Query("SELECT id as Id, name as Name, pet_type as PetType FROM pets ORDER BY id DESC")

	if err != nil {
		panic(err.Error())
	}

	pets := []Pet{}

	for selDB.Next() {
		var pet Pet
		var id int
		var name, petType string

		err = selDB.Scan(&id, &name, &petType)
		if err != nil {
			panic(err.Error())
		}

		pet.Id = id
		pet.Name = name
		pet.PetType = petType

		pets = append(pets, pet)

	}
	defer db.Close()
	
	templates.ExecuteTemplate(w, "home", pets)
}

func delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/delete/"):]

	db := dbConn()

	selDB, err := db.Query("SELECT id as Id, name as Name, pet_type as PetType FROM pets WHERE id=?", id)

	if err != nil {
		panic(err.Error())
	}

	pet := Pet{}

	for selDB.Next() {
		var id int
		var name, petType string

		err = selDB.Scan(&id, &name, &petType)
		if err != nil {
			panic(err.Error())
		}

		pet.Id = id
		pet.Name = name
		pet.PetType = petType

	}
	defer db.Close()
	
	templates.ExecuteTemplate(w, "delete", pet)
}

func deletePost(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/delete/"):]

	db := dbConn()

	delForm, err := db.Prepare("DELETE FROM pets WHERE id=?")
	if err != nil {
		panic(err.Error())
	}

	delForm.Exec(id)
	defer db.Close()

	http.Redirect(w, r, "/", 301)
}

func create(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("name")
		petType := r.FormValue("pet_type")

		db := dbConn()

		insForm, err := db.Prepare("INSERT INTO pets(name, pet_type) VALUES(?, ?)")
		if err != nil {
			panic(err.Error())
		}

		insForm.Exec(name, petType)
		defer db.Close()

		http.Redirect(w, r, "/", 301)
	}
	templates.ExecuteTemplate(w, "create", nil)
}


func edit(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		id := r.FormValue("id")
		name := r.FormValue("name")
		petType := r.FormValue("pet_type")

		db := dbConn()

		insForm, err := db.Prepare("UPDATE pets SET name=?, pet_type=? WHERE id=?")
		if err != nil {
			panic(err.Error())
		}

		insForm.Exec(name, petType, id)
		defer db.Close()

		http.Redirect(w, r, "/", 301)
	} else {
		id := r.URL.Path[len("/edit/"):]

		db := dbConn()

		selDB, err := db.Query("SELECT id as Id, name as Name, pet_type as PetType FROM pets WHERE id=?", id)

		if err != nil {
			panic(err.Error())
		}

		pet := Pet{}

		for selDB.Next() {
			var id int
			var name, petType string

			err = selDB.Scan(&id, &name, &petType)
			if err != nil {
				panic(err.Error())
			}

			pet.Id = id
			pet.Name = name
			pet.PetType = petType

		}
		defer db.Close()
		
		templates.ExecuteTemplate(w, "edit", pet)
	}
}