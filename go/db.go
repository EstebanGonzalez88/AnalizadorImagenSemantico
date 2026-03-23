package main

import (
	"database/sql"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type Resultado struct {
	Imagen  string `json:"imagen"`
	Edad    int    `json:"edad"`
	Emocion string `json:"emocion"`
}

func ExecuteQueryJSON(q string) []Resultado {

	db, _ := sql.Open("mysql", "root:1234@tcp(127.0.0.1:3306)/imagenes")

	q = strings.ToLower(q)

	parts := strings.Split(q, "where")
	conditions := parts[1]

	conditions = strings.ReplaceAll(conditions, "age", "edad")
	conditions = strings.ReplaceAll(conditions, "emotion", "emocion")
	conditions = strings.ReplaceAll(conditions, "gender", "genero")
	conditions = strings.ReplaceAll(conditions, "\"", "'")

	sqlQuery := "SELECT imagen, edad, emocion FROM rostros WHERE " + conditions

	rows, _ := db.Query(sqlQuery)

	var results []Resultado

	for rows.Next() {

		var r Resultado
		rows.Scan(&r.Imagen, &r.Edad, &r.Emocion)

		r.Imagen = strings.Replace(r.Imagen, "../", "/", 1)

		results = append(results, r)
	}

	return results
}
