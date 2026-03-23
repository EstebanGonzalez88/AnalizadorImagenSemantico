package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"
)

func main() {

	http.Handle("/", http.FileServer(http.Dir("../web")))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("../uploads"))))

	http.HandleFunc("/upload", uploadHandler)
	http.HandleFunc("/query", queryHandler)

	fmt.Println("Servidor en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {

	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Error imagen", 400)
		return
	}
	defer file.Close()

	filename := fmt.Sprintf("img_%d_%s", time.Now().Unix(), handler.Filename)
	path := "../uploads/" + filename

	dst, _ := os.Create(path)
	defer dst.Close()

	io.Copy(dst, file)

	go AnalyzeImage(path)

	w.Write([]byte("Imagen subida correctamente"))
}

func AnalyzeImage(path string) {

	cmd := exec.Command("../venv/bin/python", "../python/detector.py", path)

	out, err := cmd.CombinedOutput()

	fmt.Println("PYTHON:", string(out))
	if err != nil {
		fmt.Println("ERROR PY:", err)
	}
}

func queryHandler(w http.ResponseWriter, r *http.Request) {

	body, _ := io.ReadAll(r.Body)
	query := string(body)

	ok, msg := SyntaxAnalyzer(query)
	if !ok {
		json.NewEncoder(w).Encode(map[string]string{"error": msg})
		return
	}

	ok2, msg2 := SemanticAnalyzer(query)
	if !ok2 {
		json.NewEncoder(w).Encode(map[string]string{"error": msg2})
		return
	}

	results := ExecuteQueryJSON(query)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"results": results,
	})
}
