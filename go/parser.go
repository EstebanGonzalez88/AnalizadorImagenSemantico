package main

import "strings"

func SyntaxAnalyzer(q string) (bool, string) {

	q = strings.ToLower(q)

	if !strings.HasPrefix(q, "find faces where") {
		return false, "Debe iniciar con FIND faces WHERE"
	}

	return true, "OK"
}
