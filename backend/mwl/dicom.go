package mwl

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
)

type ProjectionItem struct {
	Code string
	Name string
}

type PatientProcedure struct {
	PatientID               string
	PatientName             string
	BirthDate               string
	Sex                     string
	AccessionNumber         string
	StudyCode               string
	StudyName               string
	Projections             []ProjectionItem
	Modality                string
	ScheduledDate           string
	ScheduledTime           string
	ProcedureDescription    string
	ScheduledStationAETitle string
}

func uid(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s.%d.%d.%d", prefix, binary.BigEndian.Uint32(b[0:4]), binary.BigEndian.Uint32(b[4:8]), b[0])
}

// deterministicUID genera un UID estable a partir de una clave (por ejemplo AccessionNumber),
// manteniendo la misma identidad del estudio al regenerar archivos .wl.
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
	if vr == "OB" {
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
		// item tag FFFE,E000 undefined length
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xE000))
		_ = binary.Write(buf, binary.LittleEndian, uint32(0xFFFFFFFF))
		buf.Write(it)
		// item delimitation
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0xE00D))
		_ = binary.Write(buf, binary.LittleEndian, uint32(0))
	}
	// sequence delimitation
	_ = binary.Write(buf, binary.LittleEndian, uint16(0xFFFE))
	_ = binary.Write(buf, binary.LittleEndian, uint16(0xE0DD))
	_ = binary.Write(buf, binary.LittleEndian, uint32(0))
	return buf.Bytes()
}

func codeSequenceItem(codeValue, schemeDesignator, codeMeaning string) []byte {
	var item bytes.Buffer
	item.Write(elemText(0x00080100, "SH", codeValue))        // Code Value
	item.Write(elemText(0x00080102, "SH", schemeDesignator)) // Coding Scheme Designator
	item.Write(elemText(0x00080104, "LO", codeMeaning))      // Code Meaning
	return item.Bytes()
}

func formatProjectionLabels(projections []ProjectionItem) string {
	var labels []string
	for _, pr := range projections {
		code := strings.TrimSpace(pr.Code)
		name := strings.TrimSpace(pr.Name)
		switch {
		case code != "" && name != "" && !strings.EqualFold(code, name):
			labels = append(labels, fmt.Sprintf("%s (%s)", code, name))
		case code != "":
			labels = append(labels, code)
		case name != "":
			labels = append(labels, name)
		}
	}
	return strings.Join(labels, ", ")
}

func buildSPSDescription(p PatientProcedure) string {
	baseDesc := strings.TrimSpace(p.ProcedureDescription)
	if baseDesc == "" {
		baseDesc = strings.TrimSpace(p.StudyName)
	}
	if baseDesc == "" {
		baseDesc = strings.TrimSpace(p.StudyCode)
	}
	projSummary := formatProjectionLabels(p.Projections)
	if projSummary == "" {
		return baseDesc
	}
	if baseDesc == "" {
		return projSummary
	}
	return fmt.Sprintf("%s — %s", baseDesc, projSummary)
}

func buildFileMeta(sopClassUID, sopInstanceUID string) []byte {
	var meta bytes.Buffer
	meta.Write(elem(0x00020001, "OB", "\x00\x01")) // File Meta Information Version
	meta.Write(elemText(0x00020002, "UI", sopClassUID))
	meta.Write(elemText(0x00020003, "UI", sopInstanceUID))
	meta.Write(elemText(0x00020010, "UI", "1.2.840.10008.1.2.1")) // Explicit VR Little Endian
	meta.Write(elemText(0x00020012, "UI", "1.2.40.0.13.1.1"))     // Implementation Class UID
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

func BuildMWL(p PatientProcedure) ([]byte, error) {
	sopClass := "1.2.840.10008.5.1.4.31" // Modality Worklist Information Model - FIND
	sopInst := deterministicUID("1.2.826.0.1.3680043.10.5432.0", p.AccessionNumber)
	studyUID := deterministicUID("1.2.826.0.1.3680043.10.5432.1", p.AccessionNumber)

	reqDesc := strings.TrimSpace(p.ProcedureDescription)
	if reqDesc == "" {
		reqDesc = strings.TrimSpace(p.StudyName)
	}
	spsDesc := buildSPSDescription(p)

	var ds bytes.Buffer
	ds.Write(elemText(0x00080005, "CS", "ISO_IR 192"))
	ds.Write(elemText(0x00080016, "UI", sopClass))
	ds.Write(elemText(0x00080018, "UI", sopInst))
	ds.Write(elemText(0x00080050, "SH", p.AccessionNumber))
	ds.Write(seq(0x00081110)) // Referenced Study Sequence
	ds.Write(seq(0x00081120)) // Referenced Patient Sequence
	ds.Write(elemText(0x00100010, "PN", p.PatientName))
	ds.Write(elemText(0x00100020, "LO", p.PatientID))
	ds.Write(elemText(0x00100030, "DA", p.BirthDate))
	ds.Write(elemText(0x00100040, "CS", p.Sex))
	ds.Write(elemText(0x0020000D, "UI", studyUID))
	ds.Write(elemText(0x00321060, "LO", reqDesc)) // Requested Procedure Description

	// Requested Procedure Code Sequence (0032,1064) si hay código de estudio asignado
	if strings.TrimSpace(p.StudyCode) != "" {
		meaning := strings.TrimSpace(p.StudyName)
		if meaning == "" {
			meaning = reqDesc
		}
		ds.Write(seq(0x00321064, codeSequenceItem(p.StudyCode, "SYMLIST", meaning)))
	}

	ds.Write(elemText(0x00401001, "SH", p.AccessionNumber)) // Requested Procedure ID

	// Scheduled Procedure Step Sequence (0040,0100)
	var sps bytes.Buffer
	sps.Write(elemText(0x00080060, "CS", p.Modality))
	sps.Write(elemText(0x00400001, "AE", p.ScheduledStationAETitle))
	sps.Write(elemText(0x00400002, "DA", p.ScheduledDate))
	sps.Write(elemText(0x00400003, "TM", p.ScheduledTime))
	sps.Write(elemText(0x00400007, "LO", spsDesc))
	sps.Write(elemText(0x00400009, "SH", p.AccessionNumber)) // SPS ID

	// Scheduled Protocol Code Sequence (0040,0008) con las proyecciones seleccionadas
	
	// Scheduled Protocol Code Sequence (0040,0008)
	var protoItems [][]byte
	studyCode := strings.TrimSpace(p.StudyCode)
	studyMeaning := strings.TrimSpace(p.StudyName)
	if studyMeaning == "" {
		studyMeaning = reqDesc
	}
	if studyMeaning == "" {
		studyMeaning = studyCode
	}

	// Si hay código de menú/estudio (ej. FCR700F-0000), incluirlo en ScheduledProtocolCodeSequence
	if studyCode != "" {
		protoItems = append(protoItems, codeSequenceItem(studyCode, "SYMLIST", studyMeaning))
	}

	// Agregar también las proyecciones seleccionadas si existen
	for _, pr := range p.Projections {
		code := strings.TrimSpace(pr.Code)
		if code == "" || strings.EqualFold(code, studyCode) {
			continue
		}
		meaning := strings.TrimSpace(pr.Name)
		if meaning == "" {
			meaning = code
		}
		protoItems = append(protoItems, codeSequenceItem(code, "SYMLIST_PROJ", meaning))
	}

	if len(protoItems) > 0 {
		sps.Write(seq(0x00400008, protoItems...))
	}

	ds.Write(seq(0x00400100, sps.Bytes()))

	file := bytes.NewBuffer(nil)
	file.Write(make([]byte, 128))
	file.WriteString("DICM")
	file.Write(buildFileMeta(sopClass, sopInst))
	file.Write(ds.Bytes())
	return file.Bytes(), nil
}