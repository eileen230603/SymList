package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

type appointment struct {
	PatientID       string `json:"patientId"`
	PatientName     string `json:"patientName"`
	BirthDate       string `json:"birthDate"`
	Sex             string `json:"sex"`
	AccessionNumber string `json:"accessionNumber"`
	Modality        string `json:"modality"`
	ScheduledDate   string `json:"scheduledDate"`
	ScheduledTime   string `json:"scheduledTime"`
	Description     string `json:"procedureDescription"`
	Station         string `json:"scheduledStationAETitle"`
}

func appointments(now time.Time) []appointment {
	date := now.Format("20060102")
	return []appointment{
		{"RIS001", "FICTICIO^ANA", "19840212", "F", "RIS-DEMO-001", "CT", date, "080000", "Tomografía de cráneo", "FCR-CSL"},
		{"RIS002", "FICTICIO^BRUNO", "19790524", "M", "RIS-DEMO-002", "MR", date, "090000", "Resonancia de rodilla", "FCR-CSL"},
		{"RIS003", "FICTICIO^CLARA", "19921103", "F", "RIS-DEMO-003", "US", date, "100000", "Ecografía abdominal", "FCR-CSL"},
		{"RIS004", "FICTICIO^DIEGO", "19870719", "M", "RIS-DEMO-004", "DX", date, "110000", "Radiografía de tórax", "FCR-CSL"},
		{"RIS005", "FICTICIO^ELENA", "19730408", "F", "RIS-DEMO-005", "MG", date, "120000", "Mamografía bilateral", "FCR-CSL"},
	}
}

type fields = map[string]any

func bundle(base string, now time.Time) fields {
	rows := appointments(now)
	entries := make([]fields, 0, 2*len(rows))
	orders := make([]fields, 0, len(rows))
	for _, row := range rows {
		id := strings.ToLower(row.AccessionNumber)
		orderRef := "ServiceRequest/" + id
		patient := fields{"reference": "Patient/" + row.PatientID, "display": row.PatientName}
		identifier := []fields{{"value": row.AccessionNumber}}
		service := fields{
			"text":   row.Description,
			"coding": []fields{{"system": "http://dicom.nema.org/resources/ontology/DCM", "code": row.Modality}},
		}
		start, err := time.ParseInLocation("20060102150405", row.ScheduledDate+row.ScheduledTime, now.Location())
		if err != nil {
			panic(err) // The schedule above contains fixed, valid times.
		}
		entries = append(entries, fields{
			"fullUrl": base + "/fhir/Appointment/" + id,
			"search":  fields{"mode": "match"},
			"resource": fields{
				"resourceType": "Appointment", "id": id, "status": "booked", "identifier": identifier,
				"serviceType": []fields{service}, "description": row.Description,
				"start": start.Format(time.RFC3339), "end": start.Add(30 * time.Minute).Format(time.RFC3339),
				"participant": []fields{{"actor": patient, "status": "accepted"}},
				"basedOn":     []fields{{"reference": orderRef}},
			},
		})
		// SymList reads subject and code from ServiceRequest. In R4, Appointment uses participant and serviceType.
		orders = append(orders, fields{
			"fullUrl": base + "/fhir/" + orderRef,
			"search":  fields{"mode": "include"},
			"resource": fields{
				"resourceType": "ServiceRequest", "id": id, "status": "active", "intent": "order",
				"identifier": identifier, "subject": patient, "code": service,
				"occurrenceDateTime": start.Format(time.RFC3339),
			},
		})
	}
	return fields{
		"resourceType": "Bundle", "type": "searchset", "total": len(rows),
		"link":  []fields{{"relation": "self", "url": base + "/fhir/Appointment"}},
		"entry": append(entries, orders...),
	}
}

func writeJSON(w http.ResponseWriter, contentType string, value any) {
	w.Header().Set("Content-Type", contentType)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

func main() {
	host := os.Getenv("RIS_HOST")
	if host == "" {
		host = "::1"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/appointments", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, "application/json", appointments(time.Now()))
	})
	mux.HandleFunc("GET /fhir/Appointment", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, "application/fhir+json", bundle("http://"+r.Host, time.Now()))
	})
	server := &http.Server{Addr: net.JoinHostPort(host, "8082"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("RIS simulado en http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
