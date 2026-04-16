package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Employee struct {
	ID         string `json:"id"`
	StaffNo    string `json:"staff_no"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

type Attendance struct {
	ID        string `json:"id"`
	StaffNo   string `json:"staff_no"`
	Timestamp string `json:"timestamp"`
	PunchType string `json:"punch_type"` // IN or OUT
}

var employees = []Employee{
	{ID: "1", StaffNo: "EMP001", Name: "Rachel Murithi", Department: "IT"},
	{ID: "2", StaffNo: "EMP002", Name: "Brian Otieno", Department: "HR"},
}

var attendanceLogs = []Attendance{
	{ID: "A1", StaffNo: "EMP001", Timestamp: "2026-04-15 08:00:00", PunchType: "IN"},
	{ID: "A2", StaffNo: "EMP001", Timestamp: "2026-04-15 17:10:00", PunchType: "OUT"},
	{ID: "A3", StaffNo: "EMP002", Timestamp: "2026-04-15 08:20:00", PunchType: "IN"},
}

func main() {
	http.HandleFunc("/employees", getEmployees)
	http.HandleFunc("/attendance", getAttendance)

	log.Println("Dummy System A running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func getEmployees(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(employees),
		"data":  employees,
	})
}

func getAttendance(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(attendanceLogs),
		"data":  attendanceLogs,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
