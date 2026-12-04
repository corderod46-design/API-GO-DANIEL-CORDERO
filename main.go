package main

import (
	"encoding/json"
	"net/http"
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
func obtenerRecursos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(medicamentos)
}
func main() {
	http.HandleFunc("/recursos", obtenerRecursos)
	http.ListenAndServe(":8080", nil)
}