package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const validConsumerKey = "demo_key"
const validConsumerSecret = "demo_secret"
const issuedToken = "demo_wingubox_token"

type ClockPayload struct {
	DeviceID  string `json:"device-id"`
	StaffNo   string `json:"staff-no"`
	Timestamp string `json:"timestamp"`
}

func main() {
	http.HandleFunc("/v1/hrm/token", getToken)
	http.HandleFunc("/v1/hrm/clock-in", clockIn)
	http.HandleFunc("/v1/hrm/clock-out", clockOut)

	log.Println("Dummy Wingubox running on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func getToken(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Basic ") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing basic auth"})
		return
	}

	encoded := strings.TrimPrefix(auth, "Basic ")
	decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid basic auth"})
		return
	}

	decoded := string(decodedBytes)
	expected := validConsumerKey + ":" + validConsumerSecret
	if decoded != expected {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"results": map[string]interface{}{
			"data": map[string]string{
				"token": issuedToken,
			},
		},
	})
}

func clockIn(w http.ResponseWriter, r *http.Request) {
	if !validBearer(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid bearer token"})
		return
	}

	var payload ClockPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad payload"})
		return
	}

	log.Printf("CLOCK-IN received: %+v\n", payload)
	writeJSON(w, http.StatusOK, map[string]string{"message": "clock-in saved"})
}

func clockOut(w http.ResponseWriter, r *http.Request) {
	if !validBearer(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid bearer token"})
		return
	}

	var payload ClockPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad payload"})
		return
	}

	log.Printf("CLOCK-OUT received: %+v\n", payload)
	writeJSON(w, http.StatusOK, map[string]string{"message": "clock-out saved"})
}

func validBearer(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	return auth == "Bearer "+issuedToken
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const validConsumerKey = "demo_key"
const validConsumerSecret = "demo_secret"
const issuedToken = "demo_wingubox_token"

type ClockPayload struct {
	DeviceID  string `json:"device-id"`
	StaffNo   string `json:"staff-no"`
	Timestamp string `json:"timestamp"`
}

func main() {
	http.HandleFunc("/v1/hrm/token", getToken)
	http.HandleFunc("/v1/hrm/clock-in", clockIn)
	http.HandleFunc("/v1/hrm/clock-out", clockOut)

	log.Println("Dummy Wingubox running on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func getToken(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Basic ") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing basic auth"})
		return
	}

	encoded := strings.TrimPrefix(auth, "Basic ")
	decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid basic auth"})
		return
	}

	decoded := string(decodedBytes)
	expected := validConsumerKey + ":" + validConsumerSecret
	if decoded != expected {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"results": map[string]interface{}{
			"data": map[string]string{
				"token": issuedToken,
			},
		},
	})
}

func clockIn(w http.ResponseWriter, r *http.Request) {
	if !validBearer(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid bearer token"})
		return
	}

	var payload ClockPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad payload"})
		return
	}

	log.Printf("CLOCK-IN received: %+v\n", payload)
	writeJSON(w, http.StatusOK, map[string]string{"message": "clock-in saved"})
}

func clockOut(w http.ResponseWriter, r *http.Request) {
	if !validBearer(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid bearer token"})
		return
	}

	var payload ClockPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad payload"})
		return
	}

	log.Printf("CLOCK-OUT received: %+v\n", payload)
	writeJSON(w, http.StatusOK, map[string]string{"message": "clock-out saved"})
}

func validBearer(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	return auth == "Bearer "+issuedToken
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}