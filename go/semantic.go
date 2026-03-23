package main

import (
	"strconv"
	"strings"
)

var campos = map[string]string{
	"age":     "int",
	"emotion": "string",
	"gender":  "string",
}

func SemanticAnalyzer(q string) (bool, string) {

	q = strings.ToLower(q)

	conditions := strings.Split(q, "where")[1]
	tokens := strings.Fields(conditions)

	for i := 0; i < len(tokens); i++ {

		if tokens[i] == "and" {
			continue
		}

		field := tokens[i]
		operator := tokens[i+1]
		value := tokens[i+2]

		tipo, ok := campos[field]
		if !ok {
			return false, "Campo '" + field + "' no permitido"
		}

		if operator != ">" && operator != "=" {
			return false, "Operador inválido"
		}

		if tipo == "int" {
			_, err := strconv.Atoi(value)
			if err != nil {
				return false, "El campo " + field + " debe ser numérico"
			}
		}

		i += 2
	}

	return true, "OK"
}
