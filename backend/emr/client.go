package emr

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"symphony-worklist/backend/models"
)

func SimulatedProcedures() []models.Procedure {
	return []models.Procedure{
		{PatientID: "P001", PatientName: "DOE^JOHN", BirthDate: "19800102", Sex: "M", AccessionNumber: "ACC1001", Modality: "CT", ScheduledDate: "20261124", ScheduledTime: "090000", ProcedureDescription: "CT HEAD W/O CONTRAST", ScheduledStationAETitle: "FCR-CSL"},
		{PatientID: "P002", PatientName: "ROE^JANE", BirthDate: "19920315", Sex: "F", AccessionNumber: "ACC1002", Modality: "MR", ScheduledDate: "20261124", ScheduledTime: "103000", ProcedureDescription: "MRI BRAIN", ScheduledStationAETitle: "FCR-CSL"},
		{PatientID: "P003", PatientName: "SMITH^ANA", BirthDate: "19751230", Sex: "F", AccessionNumber: "ACC1003", Modality: "US", ScheduledDate: "20261124", ScheduledTime: "111500", ProcedureDescription: "ABDOMINAL ULTRASOUND", ScheduledStationAETitle: "FCR-CSL"},
	}
}

func Fetch(url string) ([]models.Procedure, error) {
	if strings.TrimSpace(url) == "" {
		return nil, fmt.Errorf("empty EMR/RIS URL")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("emr/ris status %s", resp.Status)
	}
	var raw interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	if procs, ok := parseSimpleArray(raw); ok {
		return procs, nil
	}
	if procs, ok := parseFHIRBundle(raw); ok {
		return procs, nil
	}
	return nil, fmt.Errorf("unsupported EMR/RIS response format")
}

func parseSimpleArray(raw interface{}) ([]models.Procedure, bool) {
	arr, ok := raw.([]interface{})
	if !ok {
		if m, ok := raw.(map[string]interface{}); ok {
			if v, ok := m["procedures"]; ok {
				arr, ok = v.([]interface{})
			}
		}
	}
	if !ok || arr == nil {
		return nil, false
	}
	out := make([]models.Procedure, 0, len(arr))
	for _, it := range arr {
		m, ok := it.(map[string]interface{})
		if !ok {
			continue
		}
		p := models.Procedure{
			PatientID:               sval(m, "patientId", "PatientID"),
			PatientName:             sval(m, "patientName", "PatientName"),
			BirthDate:               sval(m, "birthDate", "BirthDate"),
			Sex:                     sval(m, "sex", "Sex"),
			AccessionNumber:         sval(m, "accessionNumber", "AccessionNumber"),
			Modality:                sval(m, "modality", "Modality"),
			ScheduledDate:           sval(m, "scheduledDate", "ScheduledDate"),
			ScheduledTime:           sval(m, "scheduledTime", "ScheduledTime"),
			ProcedureDescription:    sval(m, "procedureDescription", "ProcedureDescription"),
			ScheduledStationAETitle: sval(m, "scheduledStationAETitle", "ScheduledStationAETitle"),
		}
		var attributes struct {
			*models.DICOMDetails
			StudyInstanceUID       string  `json:"studyInstanceUID"`
			ReferringPhysicianName *string `json:"referringPhysicianName"`
		}
		encoded, err := json.Marshal(m)
		if err != nil || json.Unmarshal(encoded, &attributes) != nil {
			continue
		}
		p.DICOMDetails = attributes.DICOMDetails
		p.StudyInstanceUID = attributes.StudyInstanceUID
		p.ReferringPhysicianName = attributes.ReferringPhysicianName
		if p.AccessionNumber != "" {
			out = append(out, p)
		}
	}
	return out, len(out) > 0
}

func parseFHIRBundle(raw interface{}) ([]models.Procedure, bool) {
	m, ok := raw.(map[string]interface{})
	if !ok || sval(m, "resourceType") != "Bundle" {
		return nil, false
	}
	entries, _ := m["entry"].([]interface{})
	out := []models.Procedure{}
	for _, e := range entries {
		em, _ := e.(map[string]interface{})
		res, _ := em["resource"].(map[string]interface{})
		if res == nil {
			continue
		}
		rt := sval(res, "resourceType")
		if rt != "ServiceRequest" && rt != "Appointment" && rt != "ImagingStudy" {
			continue
		}
		acc := firstIdentifierValue(res)
		if acc == "" {
			acc = sval(res, "id")
		}
		p := models.Procedure{
			PatientID:               nestedRefID(res, "subject"),
			PatientName:             nestedDisplay(res, "subject"),
			AccessionNumber:         acc,
			Modality:                firstCodingCode(res),
			ScheduledDate:           extractDate(res),
			ScheduledTime:           extractTime(res),
			ProcedureDescription:    firstCodeText(res),
			ScheduledStationAETitle: "EMR",
		}
		if p.PatientName == "" {
			p.PatientName = p.PatientID
		}
		if p.Modality == "" {
			p.Modality = "OT"
		}
		if p.AccessionNumber != "" {
			out = append(out, p)
		}
	}
	return out, len(out) > 0
}

func sval(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch t := v.(type) {
			case string:
				return t
			case float64:
				return fmt.Sprintf("%.0f", t)
			}
		}
	}
	return ""
}

func firstIdentifierValue(res map[string]interface{}) string {
	ids, _ := res["identifier"].([]interface{})
	for _, id := range ids {
		m, _ := id.(map[string]interface{})
		if v := sval(m, "value"); v != "" {
			return v
		}
	}
	return ""
}

func nestedRefID(res map[string]interface{}, key string) string {
	m, _ := res[key].(map[string]interface{})
	ref := sval(m, "reference")
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ref
}

func nestedDisplay(res map[string]interface{}, key string) string {
	m, _ := res[key].(map[string]interface{})
	return sval(m, "display")
}

func firstCodingCode(res map[string]interface{}) string {
	if m, ok := res["code"].(map[string]interface{}); ok {
		if c := codingCode(m); c != "" {
			return c
		}
	}
	if arr, ok := res["orderDetail"].([]interface{}); ok {
		for _, it := range arr {
			if m, ok := it.(map[string]interface{}); ok {
				if c := codingCode(m); c != "" {
					return c
				}
			}
		}
	}
	return ""
}

func codingCode(m map[string]interface{}) string {
	codings, _ := m["coding"].([]interface{})
	for _, c := range codings {
		cm, _ := c.(map[string]interface{})
		if v := sval(cm, "code"); v != "" {
			return strings.ToUpper(v)
		}
	}
	return ""
}

func firstCodeText(res map[string]interface{}) string {
	if m, ok := res["code"].(map[string]interface{}); ok {
		if t := sval(m, "text"); t != "" {
			return t
		}
	}
	return sval(res, "description")
}

func extractDate(res map[string]interface{}) string {
	for _, k := range []string{"occurrenceDateTime", "start"} {
		if v := sval(res, k); len(v) >= 10 {
			return strings.ReplaceAll(v[:10], "-", "")
		}
	}
	return time.Now().Format("20060102")
}

func extractTime(res map[string]interface{}) string {
	for _, k := range []string{"occurrenceDateTime", "start"} {
		if v := sval(res, k); len(v) >= 16 {
			t := v[11:16]
			return strings.ReplaceAll(t, ":", "") + "00"
		}
	}
	return "080000"
}
