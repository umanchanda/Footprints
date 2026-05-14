package main

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"text/template"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

type Footprint struct {
	ConstructionYear string
	Bin              string
	Moddate          string
	Stattype         string
	ID               string
	Heightroof       string
	ShapeArea        string
	ShapeLen         string
	Geomsource       string
}

var (
	username = "mzyygnzbzeszgb"
	host     = "ec2-52-203-98-126.compute-1.amazonaws.com"
	port     = "5432"
	dbName   = "dcqcboq15tcb1e"
)

func connectToDB() *sql.DB {
	passwordFile, err := os.ReadFile("password")
	if err != nil {
		log.Fatal(err)
	}
	password := string(passwordFile)

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", username, password, host, port, dbName)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	return db
}

func createTable(db *sql.DB) {
	createSQLStatement := `CREATE TABLE IF NOT EXISTS footprints (
		ConstructionYear integer,
		Bin integer,
		Moddate date,
		Stattype text,
		Id integer,
		Heightroof numeric,
		ShapeArea numeric,
		ShapeLen numeric,
		Geomsource text
	)`
	if _, err := db.Exec(createSQLStatement); err != nil {
		log.Fatal(err)
	}
}

func insertData(db *sql.DB, filename string) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	reader := csv.NewReader(bufio.NewReader(f))
	for {
		line, err := reader.Read()
		if err == io.EOF {
			break
		} else if err != nil {
			log.Fatal(err)
		}

		insertSQLStatement := `INSERT INTO footprints (ConstructionYear, Bin, Moddate, Stattype, Id, Heightroof, ShapeArea, ShapeLen, Geomsource)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`
		var id int
		err = db.QueryRow(insertSQLStatement, line[0], line[1], line[4], line[5], line[6], line[7], line[10], line[11], line[14]).Scan(&id)
		if err != nil {
			log.Println(err)
		}
	}
}

func constructionYears(db *sql.DB) []string {
	rows, err := db.Query(`SELECT constructionyear FROM footprints LIMIT 50`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var years []string
	for rows.Next() {
		var year string
		if err := rows.Scan(&year); err != nil {
			log.Fatal(err)
		}
		years = append(years, year)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	return years
}

func index(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func constructionHTML(years []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t, err := template.ParseFiles("constructionyear.gohtml")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := map[string]interface{}{"years": years}
		if err := t.Execute(w, data); err != nil {
			log.Println(err)
		}
	}
}

func main() {
	db := connectToDB()
	defer db.Close()

	years := constructionYears(db)

	r := mux.NewRouter()
	r.HandleFunc("/", index)
	r.HandleFunc("/constructionyears", constructionHTML(years))
	log.Fatal(http.ListenAndServe(":8000", r))
}
