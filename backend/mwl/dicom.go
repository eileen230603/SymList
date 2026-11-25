package mwl

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strings"
)

func uid(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s.%d.%d.%d", prefix, binary.BigEndian.Uint32(b[0:4]), binary.BigEndian.Uint32(b[4:8]), b[0])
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

func buildFileMeta(sopClassUID, sopInstanceUID string) []byte {
	var meta bytes.Buffer
	meta.Write(elem(0x00020001, "OB", "\x00\x01")) // File Meta Information Version
	meta.Write(elemText(0x00020002, "UI", sopClassUID))
	meta.Write(elemText(0x00020003, "UI", sopInstanceUID))
	meta.Write(elemText(0x00020010, "UI", "1.2.840.10008.1.2.1")) // Explicit VR Little Endian
	meta.Write(elemText(0x00020012, "UI", "1.2.40.0.13.1.1"))     // Implementation Class UID (DCMTK-like arbitrary)
	meta.Write(elemText(0x00020013, "SH", "SYMPHONY1"))

	metaBytes := meta.Bytes()
	// group length (0002,0000) UL
	var head bytes.Buffer
	head.Write([]byte{128: 0}[:0]) // noop
	buf := bytes.NewBuffer(nil)
	_ = binary.Write(buf, binary.LittleEndian, uint16(0x0002))
	_ = binary.Write(buf, binary.LittleEndian, uint16(0x0000))
	buf.WriteString("UL")
	_ = binary.Write(buf, binary.LittleEndian, uint16(4))
	_ = binary.Write(buf, binary.LittleEndian, uint32(len(metaBytes)))
	buf.Write(metaBytes)
	_ = head
	return buf.Bytes()
}

func BuildMWL(p PatientProcedure) ([]byte, error) {
	sopClass := "1.2.840.10008.5.1.4.31" // Modality Worklist Information Model - FIND
	sopInst := uid("1.2.826.0.1.3680043.10.5432")
	studyUID := uid("1.2.826.0.1.3680043.10.5432.1")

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
	ds.Write(elemText(0x00321060, "LO", p.ProcedureDescription)) // Requested Procedure Description
	ds.Write(elemText(0x00401001, "SH", p.AccessionNumber))      // Requested Procedure ID

	// Scheduled Procedure Step Sequence
	var sps bytes.Buffer
	sps.Write(elemText(0x00080060, "CS", p.Modality))
	sps.Write(elemText(0x00400001, "AE", p.ScheduledStationAETitle))
	sps.Write(elemText(0x00400002, "DA", p.ScheduledDate))
	sps.Write(elemText(0x00400003, "TM", p.ScheduledTime))
	sps.Write(elemText(0x00400007, "LO", p.ProcedureDescription))
	sps.Write(elemText(0x00400009, "SH", p.AccessionNumber)) // SPS ID
	ds.Write(seq(0x00400100, sps.Bytes()))

	file := bytes.NewBuffer(nil)
	file.Write(make([]byte, 128))
	file.WriteString("DICM")
	file.Write(buildFileMeta(sopClass, sopInst))
	file.Write(ds.Bytes())
	return file.Bytes(), nil
}

type PatientProcedure struct {
	PatientID               string
	PatientName             string
	BirthDate               string
	Sex                     string
	AccessionNumber         string
	Modality                string
	ScheduledDate           string
	ScheduledTime           string
	ProcedureDescription    string
	ScheduledStationAETitle string
}
