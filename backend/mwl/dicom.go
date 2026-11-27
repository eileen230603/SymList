package mwl

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"

	"symphony-worklist/backend/models"
)

const explicitLittleEndian = "1.2.840.10008.1.2.1"

func longExplicitVR(vr string) bool {
	switch vr {
	case "AE", "AS", "AT", "CS", "DA", "DS", "DT", "FL", "FD", "IS", "LO", "LT", "PN", "SH", "SL", "SS", "ST", "TM", "UI", "UL", "US":
		return false
	default:
		return true
	}
}

func uid(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s.%d.%d.%d", prefix, binary.BigEndian.Uint32(b[0:4]), binary.BigEndian.Uint32(b[4:8]), b[0])
}

func deterministicUID(prefix, key string) string {
	cleanKey := strings.TrimSpace(key)
	if cleanKey == "" {
		return uid(prefix)
	}
	sum := sha256.Sum256([]byte(cleanKey))
	u1 := binary.BigEndian.Uint32(sum[0:4])
	u2 := binary.BigEndian.Uint32(sum[4:8])
	u3 := binary.BigEndian.Uint32(sum[8:12])
	return fmt.Sprintf("%s.%d.%d.%d", prefix, u1, u2, u3)
}

func padEven(b []byte, vr string) []byte {
	if len(b)%2 == 0 {
		return b
	}
	pad := byte(' ')
	if vr == "UI" || vr == "OB" || vr == "OW" {
		pad = 0x00
	}
	return append(b, pad)
}

func elem(tag uint32, vr, value string) []byte {
	g := uint16(tag >> 16)
	e := uint16(tag & 0xFFFF)
	v := padEven([]byte(value), vr)
	vl := uint16(len(v))
	buf := bytes.NewBuffer(nil)
	_ = binary.Write(buf, binary.LittleEndian, g)
	_ = binary.Write(buf, binary.LittleEndian, e)
	buf.WriteString(vr)
	if longExplicitVR(vr) {
		buf.Write([]byte{0, 0})
		_ = binary.Write(buf, binary.LittleEndian, uint32(len(v)))
	} else {
		_ = binary.Write(buf, binary.LittleEndian, vl)
	}
	buf.Write(v)
	return buf.Bytes()
}

func elemText(tag uint32, vr, value string) []byte {
	return elem(tag, vr, strings.TrimSpace(value))
}

func seq(tag uint32, items ...[]byte) []byte {
	g := uint16(tag >> 16)
	e := uint16(tag & 0xFFFF)
	buf := bytes.NewBuffer(nil)
	_ = binary.Write(buf, binary.LittleEndian, g)
	_ = binary.Write(buf, binary.LittleEndian, e)
	buf.WriteString("SQ")
	buf.Write([]byte{0x00, 0x00})                                  // reserved
	_ = binary.Write(buf, binary.LittleEndian, uint32(0xFFFFFFFF)) // undefined length
	for _, it := range items {
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xE000))
		_ = binary.Write(buf, binary.LittleEndian, uint32(0xFFFFFFFF))
		buf.Write(it)
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xE00D))
		_ = binary.Write(buf, binary.LittleEndian, uint32(0))
	}
	_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
	_ = binary.Write(buf, binary.LittleEndian, uint16(0xE0DD))
	_ = binary.Write(buf, binary.LittleEndian, uint32(0))
	return buf.Bytes()
}

func buildFileMeta(sopClassUID, sopInstanceUID string) []byte {
	var meta bytes.Buffer
	meta.Write(elem(0x00020001, "OB", "\x00\x01"))
	meta.Write(elemText(0x00020002, "UI", sopClassUID))
	meta.Write(elemText(0x00020003, "UI", sopInstanceUID))
	meta.Write(elemText(0x00020010, "UI", explicitLittleEndian))
	meta.Write(elemText(0x00020012, "UI", "1.2.40.0.13.1.1"))
	meta.Write(elemText(0x00020013, "SH", "SYMPHONY1"))

	metaBytes := meta.Bytes()
	buf := bytes.NewBuffer(nil)
	_ = binary.Write(buf, binary.LittleEndian, uint16(0x0002))
	_ = binary.Write(buf, binary.LittleEndian, uint16(0x0000))
	buf.WriteString("UL")
	_ = binary.Write(buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(buf, binary.LittleEndian, uint32(len(metaBytes)))
	buf.Write(metaBytes)
	return buf.Bytes()
}

func writeValue(out *bytes.Buffer, field, value string) {
	tag := models.DICOMTags[field]
	out.Write(elemText(tag.Number, tag.VR, value))
}

func codeItem(code models.DICOMCode) []byte {
	var item bytes.Buffer
	writeValue(&item, "codeValue", code.Value)
	writeValue(&item, "codingSchemeDesignator", code.Scheme)
	if code.Version != "" {
		writeValue(&item, "codingSchemeVersion", code.Version)
	}
	writeValue(&item, "codeMeaning", code.Meaning)
	return item.Bytes()
}

func fallback(value, defaultValue string) string {
	if strings.TrimSpace(value) == "" {
		return defaultValue
	}
	return value
}

func BuildMWL(p models.Procedure) ([]byte, error) {
	sopClass := "1.2.840.10008.5.1.4.31"
	sopInst := deterministicUID("1.2.826.0.1.3680043.10.5432.0", p.AccessionNumber)
	studyUID := strings.TrimSpace(p.StudyInstanceUID)
	if studyUID == "" {
		studyUID = deterministicUID("1.2.826.0.1.3680043.10.5432.1", p.AccessionNumber)
	}

	details := p.DICOMDetails
	if details == nil {
		details = &models.DICOMDetails{}
	}

	var ds bytes.Buffer
	writeValue(&ds, "specificCharacterSet", "ISO_IR 192")
	writeValue(&ds, "sopClassUID", sopClass)
	writeValue(&ds, "sopInstanceUID", sopInst)
	writeValue(&ds, "accessionNumber", p.AccessionNumber)
	referrer := ""
	if p.ReferringPhysicianName != nil {
		referrer = *p.ReferringPhysicianName
	}
	writeValue(&ds, "referringPhysicianName", referrer)
	studyItems := make([][]byte, 0, len(details.ReferencedStudies))
	for _, ref := range details.ReferencedStudies {
		var item bytes.Buffer
		writeValue(&item, "referencedSOPClassUID", ref.ClassUID)
		writeValue(&item, "referencedSOPInstanceUID", ref.InstanceUID)
		studyItems = append(studyItems, item.Bytes())
	}
	ds.Write(seq(models.DICOMTags["referencedStudies"].Number, studyItems...))
	ds.Write(seq(models.DICOMTags["referencedPatients"].Number))
	writeValue(&ds, "patientName", p.PatientName)
	writeValue(&ds, "patientId", p.PatientID)
	writeValue(&ds, "birthDate", p.BirthDate)
	writeValue(&ds, "sex", p.Sex)
	writeValue(&ds, "studyInstanceUID", studyUID)
	if p.ProcedureDescription != "" || details.RequestedProcedureCode == nil {
		writeValue(&ds, "procedureDescription", p.ProcedureDescription)
	}
	if code := details.RequestedProcedureCode; code != nil {
		ds.Write(seq(models.DICOMTags["requestedProcedureCode"].Number, codeItem(*code)))
	}

	var sps bytes.Buffer
	writeValue(&sps, "modality", p.Modality)
	writeValue(&sps, "scheduledStationAETitle", p.ScheduledStationAETitle)
	writeValue(&sps, "scheduledDate", p.ScheduledDate)
	writeValue(&sps, "scheduledTime", p.ScheduledTime)
	writeValue(&sps, "scheduledPerformingPhysicianName", "")
	stepDescription := fallback(details.ScheduledProcedureStepDescription, p.ProcedureDescription)
	if stepDescription != "" || len(details.ScheduledProtocolCodes) == 0 {
		writeValue(&sps, "scheduledProcedureStepDescription", stepDescription)
	}
	if len(details.ScheduledProtocolCodes) > 0 {
		items := make([][]byte, 0, len(details.ScheduledProtocolCodes))
		for _, code := range details.ScheduledProtocolCodes {
			items = append(items, codeItem(code))
		}
		sps.Write(seq(models.DICOMTags["scheduledProtocolCodes"].Number, items...))
	}
	writeValue(&sps, "scheduledProcedureStepId", fallback(details.ScheduledProcedureStepID, p.AccessionNumber))
	ds.Write(seq(models.DICOMTags["scheduledProcedureStepSequence"].Number, sps.Bytes()))
	writeValue(&ds, "requestedProcedureId", fallback(details.RequestedProcedureID, p.AccessionNumber))
	writeValue(&ds, "requestedProcedurePriority", details.RequestedProcedurePriority)

	file := bytes.NewBuffer(nil)
	file.Write(make([]byte, 128))
	file.WriteString("DICM")
	file.Write(buildFileMeta(sopClass, sopInst))
	file.Write(ds.Bytes())
	return file.Bytes(), nil
}