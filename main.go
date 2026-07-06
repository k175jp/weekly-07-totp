package main

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func generateSecret() string {
	randomBytes := make([]byte, 10)
	rand.Read(randomBytes)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randomBytes)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	secret := generateSecret()
	otpauthURL := fmt.Sprintf("otpauth://totp/TOTPExample:user?secret=%s&issuer=TOTPExample", secret)
	
	response := map[string]string{
		"secret":     secret,
		"otpauthURL": otpauthURL,
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func validateHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Secret string `json:"secret"`
		Code   string `json:"code"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	isValid, err := ValidateTOTP(request.Secret, request.Code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	response := map[string]bool{"isValid": isValid}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/generate", generateHandler)
	http.HandleFunc("/validate", validateHandler)
	http.Handle("/", http.FileServer(http.Dir(".")))

	fmt.Println("Server starting at :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
