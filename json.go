// When Go server replies to the browser or another client,
//  these functions handle the formatting and headers properly.

package main

import (
	"net/http"
	"log"
	"encoding/json"

)


func respondWithError(w http.ResponseWriter, code int, msg string) {
	if code > 500 { // Errors related to the server-end
		log.Println("Responding with 5XX error:", msg)
	}
	type errResponse struct {
		Error string `json:"error"`
	}

	respondWithJson(w, code, errResponse{
		Error: msg,
	})
}

//Helper Func => Send JSON resposes
func respondWithJson(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload) // converts Go struct, map, or slice into JSON text
	if err != nil {
		log.Printf("Failed to marshal JSON response: %v", payload)
		w.WriteHeader(500)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}