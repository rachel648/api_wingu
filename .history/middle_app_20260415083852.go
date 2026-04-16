package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	SystemAEmployeesURL  string
	SystemAAttendanceURL string
	WinguboxBaseURL      string
	WinguboxTokenURL     string
	WinguboxClockInURL   string
	WinguboxClockOutURL  string
	ConsumerKey          string
	ConsumerSecret       string
	DeviceID             string
	MiddleAppAPIKey      string
	MiddleAppPort        string
}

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

var config Config

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	config = loadConfig()

	http.HandleFunc("/api/sync/attendance", requireAPIKey(syncAttendanceHandler))
	http.HandleFunc("/api/wingubox/test-connection", requireAPIKey(testConnectionHandler))

	log.Printf("Middle App running on :%s\n", config.MiddleAppPort)
	log.Fatal(http.ListenAndServe(":"+config.MiddleAppPort, nil))
}

func loadConfig() Config {
	baseURL := os.Getenv("WINGUBOX_BASE_URL")
	port := os.Getenv("MIDDLE_APP_PORT")
	if port == "" {
		port = "8090"
	}

	cfg := Config{
		SystemAEmployeesURL:  os.Getenv("SYSTEM_A_EMPLOYEES_URL"),
		SystemAAttendanceURL: os.Getenv("SYSTEM_A_ATTENDANCE_URL"),
		WinguboxBaseURL:      baseURL,
		WinguboxTokenURL:     baseURL + "/v1/hrm/token",
		WinguboxClockInURL:   baseURL + "/v1/hrm/clock-in",
		WinguboxClockOutURL:  baseURL + "/v1/hrm/clock-out",
		ConsumerKey:          os.Getenv("CONSUMER_KEY"),
		ConsumerSecret:       os.Getenv("CONSUMER_SECRET"),
		DeviceID:             os.Getenv("DEVICE_ID"),
		MiddleAppAPIKey:      os.Getenv("MIDDLE_APP_API_KEY"),
		MiddleAppPort:        port,
	}

	validateConfig(cfg)
	return cfg
}

func validateConfig(cfg Config) {
	required := map[string]string{
		"SYSTEM_A_EMPLOYEES_URL":  cfg.SystemAEmployeesURL,
		"SYSTEM_A_ATTENDANCE_URL": cfg.SystemAAttendanceURL,
		"WINGUBOX_BASE_URL":       cfg.WinguboxBaseURL,
		"CONSUMER_KEY":            cfg.ConsumerKey,
		"CONSUMER_SECRET":         cfg.ConsumerSecret,
		"DEVICE_ID":               cfg.DeviceID,
		"MIDDLE_APP_API_KEY":      cfg.MiddleAppAPIKey,
	}

	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			log.Fatalf("Missing required environment variable: %s", key)
		}
	}
}

func requireAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-KEY")
		if apiKey == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "missing API key",
			})
			return
		}

		if apiKey != config.MiddleAppAPIKey {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid API key",
			})
			return
		}

		next.ServeHTTP(w, r)
	}
}

func testConnectionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	token, err := getWinguboxToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Wingubox connection successful",
		"token":   token,
	})
}

func syncAttendanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	attendance, err := fetchAttendanceFromSystemA()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	token, err := getWinguboxToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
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
	resp, err := http.Get(config.SystemAAttendanceURL)
	if err != nil {
		return nil, fmt.Errorf("failed to call System A: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read System A response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("System A returned error: %s", string(body))
	}

	var result AttendanceResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse attendance: %w", err)
	}

	return result.Data, nil
}

func getWinguboxToken() (string, error) {
	rawCredentials := config.ConsumerKey + ":" + config.ConsumerSecret
	credentials := base64.StdEncoding.EncodeToString([]byte(rawCredentials))

	req, err := http.NewRequest(http.MethodGet, config.WinguboxTokenURL, nil)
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
		DeviceID:  config.DeviceID,
		StaffNo:   row.StaffNo,
		Timestamp: row.Timestamp,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	url := config.WinguboxClockInURL
	if strings.ToUpper(row.PunchType) == "OUT" {
		url = config.WinguboxClockOutURL
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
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
