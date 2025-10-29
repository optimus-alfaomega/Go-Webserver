package main

import (
	"fmt"
	"net/http"
)

func main() {

	// invocación raiz http://localhost:8080/
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hola, mundo!")

	})
	/// invocación de saludo http://localhost:8080/saludo?nombre=Alex
	http.HandleFunc("/saludo", func(w http.ResponseWriter, r *http.Request) {
		nombre := r.URL.Query().Get("nombre")
		if nombre == "" {
			nombre = "visitante"
		}
		fmt.Fprintf(w, "Hola, %s!", nombre)
	})

	// invocación main con cédula http://localhost:8080/main?nombre=Alex&cedula=1234
	http.HandleFunc("/main", func(w http.ResponseWriter, r *http.Request) {
		nombre := r.URL.Query().Get("nombre")
		cedula := r.URL.Query().Get("cedula")
		if nombre == "" {
			nombre = "visitante"
		}

		fmt.Fprintf(w, "Hola, %s!", nombre)
		fmt.Fprintln(w, "")
		fmt.Fprintf(w, "Tu cédula es: %s", cedula)
	})

	fmt.Println("Servidor escuchando en http://localhost:8080")
	http.ListenAndServe(":8080", nil)

}
