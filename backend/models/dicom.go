package models

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type DICOMDetails struct {
	RequestedProcedureID              string           `json:"requestedProcedureId,omitempty"`
	RequestedProcedurePriority        string           `json:"requestedProcedurePriority,omitempty"`
	ScheduledProcedureStepID          string           `json:"scheduledProcedureStepId,omitempty"`
	ScheduledProcedureStepDescription string           `json:"scheduledProcedureStepDescription,omitempty"`
	RequestedProcedureCode            *DICOMCode       `json:"requestedProcedureCode,omitempty"`
	ScheduledProtocolCodes            []DICOMCode      `json:"scheduledProtocolCodes,omitempty"`
	ReferencedStudies                 []DICOMReference `json:"referencedStudies,omitempty"`
}

type DICOMCode struct {
	Value   string `json:"codeValue"`
	Scheme  string `json:"codingSchemeDesignator"`
	Version string `json:"codingSchemeVersion,omitempty"`
	Meaning string `json:"codeMeaning"`
}

type DICOMReference struct {
	ClassUID    string `json:"referencedSOPClassUID"`
	InstanceUID string `json:"referencedSOPInstanceUID"`
}

type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Message }

var (
	codeString = regexp.MustCompile(`^[A-Z0-9_ ]+$`)
	uidString  = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*))+$`)
	timeString = regexp.MustCompile(`^([01][0-9]|2[0-3])([0-5][0-9](([0-5][0-9]|60)(\.[0-9]{1,6})?)?)?$`)
)

func DICOMText(s string, limit int, delimiters string) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit &&
		!strings.ContainsAny(s, delimiters) && strings.IndexFunc(s, unicode.IsControl) == -1
}

func ValidPersonName(s string) bool {
	if s == "" {
		return true
	}
	groups := strings.Split(s, "=")
	if len(groups) > 3 || strings.Trim(s, "^= ") == "" {
		return false
	}
	for i, group := range groups {
		limit := vrRules["PN"].MaxLength
		if i < len(groups)-1 {
			limit--
		}
		if !DICOMText(group, limit, `\`) || strings.Count(group, "^") > 4 {
			return false
		}
	}
	return true
}

func ValidNameComponent(value string) bool {
	return value != "" && DICOMText(value, vrRules["PN"].MaxLength, `^=\`)
}

func ValidateValue(field, value string, required bool) *FieldError {
	tag, ok := TagForField(field)
	if !ok {
		return &FieldError{field, "unknown DICOM field"}
	}
	if strings.TrimSpace(value) == "" {
		if required {
			return &FieldError{field, field + " is required"}
		}
		return nil
	}
	valid := false
	limit := vrRules[tag.VR].MaxLength
	switch tag.VR {
	case "PN":
		valid = ValidPersonName(value)
	case "LO":
		valid = DICOMText(value, limit, `\`)
	case "SH":
		valid = DICOMText(value, limit, `\`)
	case "CS":
		valid = len(value) <= limit && codeString.MatchString(value)
	case "AE":
		valid = len(value) <= limit && !strings.Contains(value, `\`) && strings.IndexFunc(value, func(r rune) bool { return r < ' ' || r > '~' }) == -1
	case "UI":
		valid = len(value) <= limit && uidString.MatchString(value)
	case "DA":
		parsed, err := time.Parse("20060102", value)
		valid = err == nil && parsed.Year() > 0 && len(value) == limit
	case "TM":
		valid = timeString.MatchString(value)
	}
	if !valid {
		return &FieldError{field, field + " has an invalid DICOM " + tag.VR + " value"}
	}
	if len(tag.Values) > 0 && !slices.Contains(tag.Values, value) {
		return &FieldError{field, field + " must be one of: " + strings.Join(tag.Values, ", ")}
	}
	return nil
}

func ValidateAlternative(field string, hasValue, hasAlternative bool) *FieldError {
	if !hasValue && !hasAlternative {
		tag := DICOMTags[field]
		return &FieldError{field, "provide " + field + " or " + tag.Alternative}
	}
	return nil
}

func ValidateDateOrder(birthDate, scheduledDate string) *FieldError {
	if birthDate != "" && scheduledDate != "" && birthDate > scheduledDate {
		return &FieldError{"birthDate", "birthDate must not be after scheduledDate"}
	}
	return nil
}

func ValidateDICOM(p Procedure, strict bool) *FieldError {
	referrer := ""
	if p.ReferringPhysicianName != nil {
		referrer = *p.ReferringPhysicianName
	}
	for _, f := range []struct {
		key, value string
		required   bool
	}{
		{"patientId", p.PatientID, true}, {"patientName", p.PatientName, true},
		{"birthDate", p.BirthDate, false}, {"sex", p.Sex, false}, {"accessionNumber", p.AccessionNumber, false},
		{"studyInstanceUID", p.StudyInstanceUID, false}, {"procedureDescription", p.ProcedureDescription, false},
		{"referringPhysicianName", referrer, false}, {"modality", p.Modality, strict},
		{"scheduledDate", p.ScheduledDate, strict}, {"scheduledTime", p.ScheduledTime, strict},
		{"scheduledStationAETitle", p.ScheduledStationAETitle, strict},
	} {
		if err := ValidateValue(f.key, f.value, f.required); err != nil {
			return err
		}
	}
	if err := ValidateDateOrder(p.BirthDate, p.ScheduledDate); err != nil {
		return err
	}
	d := p.DICOMDetails
	if d == nil {
		d = &DICOMDetails{}
	}
	for _, f := range []struct{ key, value string }{
		{"requestedProcedureId", d.RequestedProcedureID}, {"scheduledProcedureStepId", d.ScheduledProcedureStepID},
		{"scheduledProcedureStepDescription", d.ScheduledProcedureStepDescription}, {"requestedProcedurePriority", d.RequestedProcedurePriority},
	} {
		if err := ValidateValue(f.key, f.value, false); err != nil {
			return err
		}
	}
	if strict {
		hasDescription := strings.TrimSpace(p.ProcedureDescription) != ""
		if err := ValidateAlternative("procedureDescription", hasDescription, d.RequestedProcedureCode != nil); err != nil {
			return err
		}
		if err := ValidateAlternative("scheduledProcedureStepDescription", hasDescription || strings.TrimSpace(d.ScheduledProcedureStepDescription) != "", len(d.ScheduledProtocolCodes) > 0); err != nil {
			return err
		}
	}
	if d.RequestedProcedureCode != nil {
		if err := validateCode("requestedProcedureCode", *d.RequestedProcedureCode); err != nil {
			return err
		}
	}
	for i, code := range d.ScheduledProtocolCodes {
		if err := validateCode(fmt.Sprintf("scheduledProtocolCodes[%d]", i), code); err != nil {
			return err
		}
	}
	for i, ref := range d.ReferencedStudies {
		prefix := fmt.Sprintf("referencedStudies[%d].", i)
		if err := ValidateValue(prefix+"referencedSOPClassUID", ref.ClassUID, true); err != nil {
			return err
		}
		if err := ValidateValue(prefix+"referencedSOPInstanceUID", ref.InstanceUID, true); err != nil {
			return err
		}
	}
	return nil
}

func validateCode(prefix string, code DICOMCode) *FieldError {
	for _, f := range []struct{ key, value string }{
		{"codeValue", code.Value}, {"codingSchemeDesignator", code.Scheme},
		{"codingSchemeVersion", code.Version}, {"codeMeaning", code.Meaning},
	} {
		tag := DICOMTags[f.key]
		if err := ValidateValue(prefix+"."+f.key, f.value, tag.Presence == "1" || tag.InputRequired); err != nil {
			return err
		}
	}
	return nil
}
