package main

import (
	"encoding/json"
	"net/http"
)

type sampleResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Error   string `json:"error,omitempty"`
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	r.ParseForm()
	json.NewEncoder(w).Encode(sampleResponse{Status: "ok", Message: "Great Success !"})
}
