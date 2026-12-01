package models

import (
	"encoding/json"
	"fmt"
	"strings"
)

type VRRule struct {
	MaxLength int    `json:"maxLength,omitempty"`
	Unit      string `json:"unit,omitempty"`
	Format    string `json:"format"`
}

var vrRules = map[string]VRRule{
	"PN": {64, "charactersPerGroup", "Up to three groups separated by =, with up to five ^-separated components per group"},
	"LO": {64, "characters", "Text without control characters or backslash"},
	"SH": {16, "characters", "Text without control characters or backslash"},
	"CS": {16, "bytes", "Uppercase ASCII letters, digits, spaces and underscores"},
	"AE": {16, "bytes", "Printable ASCII without backslash"},
	"UI": {64, "bytes", "Dot-separated decimal components without leading zeros"},
	"DA": {8, "bytes", "Valid calendar date, YYYYMMDD"},
	"TM": {14, "bytes", "HH, HHMM or HHMMSS[.ffffff]"},
	"SQ": {0, "", "Ordered items containing nested datasets"},
}

type DICOMTag struct {
	Number        uint32   `json:"-"`
	Name          string   `json:"name"`
	VR            string   `json:"vr"`
	VM            string   `json:"vm"`
	Sequences     []string `json:"sequences,omitempty"`
	Presence      string   `json:"presence,omitempty"`
	Alternative   string   `json:"alternative,omitempty"`
	MinItems      int      `json:"minItems,omitempty"`
	MaxItems      int      `json:"maxItems,omitempty"`
	Values        []string `json:"allowedValues,omitempty"`
	InputRequired bool     `json:"inputRequired,omitempty"`
}

func (t DICOMTag) String() string { return fmt.Sprintf("(%04X,%04X)", t.Number>>16, t.Number&0xffff) }

func (t DICOMTag) MarshalJSON() ([]byte, error) {
	type properties DICOMTag
	return json.Marshal(struct {
		properties
		Tag   string `json:"tag"`
		Rules VRRule `json:"rules"`
	}{properties(t), t.String(), vrRules[t.VR]})
}

func defineTag(number uint32, name, vr, vm, presence string, sequences ...string) DICOMTag {
	return DICOMTag{Number: number, Name: name, VR: vr, VM: vm, Presence: presence, Sequences: sequences}
}

func withItems(tag DICOMTag, min, max int) DICOMTag {
	tag.MinItems, tag.MaxItems = min, max
	return tag
}
func withValues(tag DICOMTag, values ...string) DICOMTag  { tag.Values = values; return tag }
func withAlternative(tag DICOMTag, field string) DICOMTag { tag.Alternative = field; return tag }
func requiredInput(tag DICOMTag) DICOMTag                 { tag.InputRequired = true; return tag }

var DICOMTags = map[string]DICOMTag{
	"specificCharacterSet":              defineTag(0x00080005, "SpecificCharacterSet", "CS", "1-n", "1C"),
	"sopClassUID":                       defineTag(0x00080016, "SOPClassUID", "UI", "1", "1"),
	"sopInstanceUID":                    defineTag(0x00080018, "SOPInstanceUID", "UI", "1", "1"),
	"patientName":                       defineTag(0x00100010, "PatientName", "PN", "1", "1"),
	"patientId":                         defineTag(0x00100020, "PatientID", "LO", "1", "1"),
	"birthDate":                         defineTag(0x00100030, "PatientBirthDate", "DA", "1", "2"),
	"sex":                               withValues(defineTag(0x00100040, "PatientSex", "CS", "1", "2"), "F", "M", "O"),
	"accessionNumber":                   defineTag(0x00080050, "AccessionNumber", "SH", "1", "2"),
	"studyInstanceUID":                  defineTag(0x0020000D, "StudyInstanceUID", "UI", "1", "1"),
	"requestedProcedureId":              defineTag(0x00401001, "RequestedProcedureID", "SH", "1", "1"),
	"procedureDescription":              withAlternative(defineTag(0x00321060, "RequestedProcedureDescription", "LO", "1", "1C"), "requestedProcedureCode"),
	"referringPhysicianName":            defineTag(0x00080090, "ReferringPhysicianName", "PN", "1", "2"),
	"requestedProcedurePriority":        withValues(defineTag(0x00401003, "RequestedProcedurePriority", "SH", "1", "2"), "STAT", "HIGH", "ROUTINE", "MEDIUM", "LOW"),
	"modality":                          defineTag(0x00080060, "Modality", "CS", "1", "1", "scheduledProcedureStepSequence"),
	"scheduledDate":                     defineTag(0x00400002, "ScheduledProcedureStepStartDate", "DA", "1", "1", "scheduledProcedureStepSequence"),
	"scheduledTime":                     defineTag(0x00400003, "ScheduledProcedureStepStartTime", "TM", "1", "1", "scheduledProcedureStepSequence"),
	"scheduledStationAETitle":           defineTag(0x00400001, "ScheduledStationAETitle", "AE", "1-n", "1", "scheduledProcedureStepSequence"),
	"scheduledPerformingPhysicianName":  defineTag(0x00400006, "ScheduledPerformingPhysicianName", "PN", "1", "2", "scheduledProcedureStepSequence"),
	"scheduledProcedureStepId":          defineTag(0x00400009, "ScheduledProcedureStepID", "SH", "1", "1", "scheduledProcedureStepSequence"),
	"scheduledProcedureStepDescription": withAlternative(defineTag(0x00400007, "ScheduledProcedureStepDescription", "LO", "1", "1C", "scheduledProcedureStepSequence"), "scheduledProtocolCodes"),
	"scheduledProcedureStepSequence":    withItems(defineTag(0x00400100, "ScheduledProcedureStepSequence", "SQ", "1", "1"), 1, 1),
	"requestedProcedureCode":            withItems(defineTag(0x00321064, "RequestedProcedureCodeSequence", "SQ", "1", "1C"), 1, 1),
	"scheduledProtocolCodes":            withItems(defineTag(0x00400008, "ScheduledProtocolCodeSequence", "SQ", "1", "1C", "scheduledProcedureStepSequence"), 1, 0),
	"referencedStudies":                 defineTag(0x00081110, "ReferencedStudySequence", "SQ", "1", "2"),
	"referencedPatients":                defineTag(0x00081120, "ReferencedPatientSequence", "SQ", "1", "2"),
	"referencedSOPClassUID":             defineTag(0x00081150, "ReferencedSOPClassUID", "UI", "1", "1", "referencedStudies", "referencedPatients"),
	"referencedSOPInstanceUID":          defineTag(0x00081155, "ReferencedSOPInstanceUID", "UI", "1", "1", "referencedStudies", "referencedPatients"),
	"codeValue":                         defineTag(0x00080100, "CodeValue", "SH", "1", "1", "requestedProcedureCode", "scheduledProtocolCodes"),
	"codingSchemeDesignator":            defineTag(0x00080102, "CodingSchemeDesignator", "SH", "1", "1", "requestedProcedureCode", "scheduledProtocolCodes"),
	"codingSchemeVersion":               defineTag(0x00080103, "CodingSchemeVersion", "SH", "1", "1C", "requestedProcedureCode", "scheduledProtocolCodes"),
	"codeMeaning":                       requiredInput(defineTag(0x00080104, "CodeMeaning", "LO", "1", "3", "requestedProcedureCode", "scheduledProtocolCodes")),
}

var fieldsByTag = func() map[uint32]string {
	fields := make(map[uint32]string, len(DICOMTags))
	for field, tag := range DICOMTags {
		fields[tag.Number] = field
	}
	return fields
}()

func FieldForTag(number uint32) string { return fieldsByTag[number] }

func TagForField(field string) (DICOMTag, bool) {
	key := field[strings.LastIndex(field, ".")+1:]
	if key == "firstNames" || key == "lastNames" {
		key = "patientName"
	}
	tag, ok := DICOMTags[key]
	return tag, ok
}
