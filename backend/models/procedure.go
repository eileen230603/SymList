package models

type Procedure struct {
	StudyID       *int64       `json:"studyId,omitempty"`
	StudyCode     string       `json:"studyCode,omitempty"`
	ProjectionIDs []int64      `json:"projectionIds,omitempty"`
	Projections   []Projection `json:"projections,omitempty"`
	*DICOMDetails
	StudyInstanceUID        string  `json:"studyInstanceUID,omitempty"`
	ID                      int64   `json:"id"`
	PatientID               string  `json:"patientId"`
	PatientName             string  `json:"patientName"`
	BirthDate               string  `json:"birthDate"`
	Sex                     string  `json:"sex"`
	AccessionNumber         string  `json:"accessionNumber"`
	Modality                string  `json:"modality"`
	ScheduledDate           string  `json:"scheduledDate"`
	ScheduledTime           string  `json:"scheduledTime"`
	ProcedureDescription    string  `json:"procedureDescription"`
	ReferringPhysicianName  *string `json:"referringPhysicianName,omitempty"`
	ScheduledStationAETitle string  `json:"scheduledStationAETitle"`
}

type Config struct {
	EMRURL       string `json:"emrUrl"`
	AETitle      string `json:"aeTitle"`
	DICOMPort    int    `json:"dicomPort"`
	UseSimulated bool   `json:"useSimulated"`
}

type StudyCatalog struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Modality string `json:"modality"`
	Active   bool   `json:"active"`
}
type Projection struct {
	ID       int64  `json:"id"`
	StudyID  *int64 `json:"studyId,omitempty"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Modality string `json:"modality"`
	Active   bool   `json:"active"`
}
