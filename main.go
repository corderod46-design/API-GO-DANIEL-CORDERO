package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)
type Medicamento struct {
	ID int `json:"id"`
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
	Cantidad int `json:"cantidad"`
	Precio float64 `json:"precio"`
}
var medicamentos = []Medicamento{
	{ID:1,Codigo:"MED-001", Nombre:"Acetaminofén 500 mg",Cantidad: 30, Precio: 2.50},
	{ID:2,Codigo:"MED-002", Nombre:"Ibuprofeno 400 mg",Cantidad: 30, Precio: 1.80},
	{ID:3,Codigo:"MED-003", Nombre:"Loratadina 10 mg",Cantidad: 10, Precio: 0.98},
}
func responderJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}
func manejarColeccion(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		responderJSON(w, http.StatusOK, medicamentos)

	case http.MethodPost:
		var nuevo Medicamento
		if err := json.NewDecoder(r.Body).Decode(&nuevo); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		if strings.TrimSpace(nuevo.Codigo) == "" || strings.TrimSpace(nuevo.Nombre) == "" || nuevo.Cantidad < 0 || nuevo.Precio <= 0 {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "Datos incompletos o inválidos"})
			return
		}

		nuevoID := 1
		for _, m := range medicamentos {
			if m.ID >= nuevoID {
				nuevoID = m.ID + 1
			}
		}
		nuevo.ID = nuevoID
		medicamentos = append(medicamentos, nuevo)
		responderJSON(w, http.StatusCreated, nuevo)

	default:
		responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
	}
}
func manejarPorID(w http.ResponseWriter, r *http.Request) {
	idTexto := strings.TrimPrefix(r.URL.Path, "/recursos/")
	id, err := strconv.Atoi(idTexto)
	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest, map[string]string{"error": "ID inválido"})
		return
	}

	if r.Method == http.MethodGet {
		for _, m := range medicamentos {
			if m.ID == id {
				responderJSON(w, http.StatusOK, m)
				return
			}
		}
		responderJSON(w, http.StatusNotFound, map[string]string{"error": "Medicamento no encontrado"})
		return
	}

	responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Método no permitido"})
}

func main() {
	http.HandleFunc("/recursos", manejarColeccion)
	http.HandleFunc("/recursos/", manejarPorID)
	http.ListenAndServe(":8080", nil)
}