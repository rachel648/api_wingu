package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

const (
	// ===== System A =====
	systemAEmployeesURL  = "http://127.0.0.1:8081/employees"
	systemAAttendanceURL = "http://127.0.0.1:8081/attendance"

	// ===== Wingubox =====
	winguboxBaseURL     = "http://127.0.0.1:8082"
	winguboxTokenURL    = winguboxBaseURL + "/v1/hrm/token"
	winguboxClockInURL  = winguboxBaseURL + "/v1/hrm/clock-in"
	winguboxClockOutURL = winguboxBaseURL + "/v1/hrm/clock-out"
)

const (
	consumerKey    = "demo_key"
	consumerSecret = "demo_secret"
	deviceID       = "DEVICE001"
)

type Attendance struct {
	ID        string `json:"id"`
	StaffNo   string `json:"staff_no"`
	Timestamp string `json:"timestamp"`
	PunchType string `json:"punch_type"`
}

type AttendanceResponse struct {
	Count int          `json:"count"`
	Data  []Attendance `json:"data"`
}

type TokenResponse struct {
	Results struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	} `json:"results"`
}

type WinguboxClockPayload struct {
	DeviceID  string `json:"device-id"`
	StaffNo   string `json:"staff-no"`
	Timestamp string `json:"timestamp"`
}

func main() {
	http.HandleFunc("/api/sync/attendance", syncAttendanceHandler)
	http.HandleFunc("/api/wingubox/test-connection", testConnectionHandler)

	log.Println("Middle App running on :8090")
	log.Fatal(http.ListenAndServe(":8090", nil))
}

func testConnectionHandler(w http.ResponseWriter, r *http.Request) {
	token, err := getWinguboxToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Wingubox connection successful",
		"token":   token,
	})
}

func syncAttendanceHandler(w http.ResponseWriter, r *http.Request) {
	attendance, err := fetchAttendanceFromSystemA()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	token, err := getWinguboxToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	successCount := 0
	failCount := 0
	results := make([]map[string]string, 0)

	for _, row := range attendance {
		err := sendToWingubox(row, token)
		if err != nil {
			failCount++
			results = append(results, map[string]string{
				"staff_no": row.StaffNo,
				"status":   "failed",
				"error":    err.Error(),
			})
			continue
		}

		successCount++
		results = append(results, map[string]string{
			"staff_no": row.StaffNo,
			"status":   "success",
			"type":     row.PunchType,
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message":       "attendance sync complete",
		"total_records": len(attendance),
		"success_count": successCount,
		"fail_count":    failCount,
		"results":       results,
	})
}

func fetchAttendanceFromSystemA() ([]Attendance, error) {
	resp, err := http.Get(systemAAttendanceURL)
	if err != nil {
		return nil, fmt.Errorf("failed to call System A: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read System A response: %w", err)
	}

	var result AttendanceResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse attendance: %w", err)
	}

	return result.Data, nil
}

func getWinguboxToken() (string, error) {
	credentials := base64.StdEncoding.EncodeToString([]byte(consumerKey + ":" + consumerSecret))

	req, err := http.NewRequest("GET", winguboxTokenURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Basic "+credentials)
	req.Header.Set("Wingubox-App", "payroll(ke)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to request Wingubox token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Wingubox token failed: %s", string(body))
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	return tokenResp.Results.Data.Token, nil
}

func sendToWingubox(row Attendance, token string) error {
	payload := WinguboxClockPayload{
		DeviceID:  deviceID,
		StaffNo:   row.StaffNo,
		Timestamp: row.Timestamp,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := winguboxClockInURL
	if row.PunchType == "OUT" {
		url = winguboxClockOutURL
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Wingubox-App", "payroll(ke)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send record: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("wingubox rejected record: %s", string(body))
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
