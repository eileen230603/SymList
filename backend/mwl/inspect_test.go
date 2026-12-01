package mwl

import (
	"encoding/binary"
	"testing"
)

func TestInspectDefinedLengthAndTruncation(t *testing.T) {
	file := append(make([]byte, 128), []byte("DICM")...)
	file = append(file, buildFileMeta("1.2.840.10008.5.1.4.31", "2.25.1234")...)
	value := elemText(0x00080060, "CS", "DX")
	item := binary.LittleEndian.AppendUint32([]byte{0xfe, 0xff, 0x00, 0xe0}, uint32(len(value)))
	sequence := binary.LittleEndian.AppendUint32([]byte{0x40, 0, 0, 1, 'S', 'Q', 0, 0}, uint32(len(item)+len(value)))
	file = append(file, sequence...)
	file = append(file, item...)
	file = append(file, value...)
	got := inspectDataset(file)
	if len(got.Elements) != 1 || len(got.Elements[0].Items) != 1 || len(got.Elements[0].Items[0]) != 1 || *got.Elements[0].Items[0][0].Value != "DX" {
		t.Fatalf("defined-length sequence not decoded: %+v", got)
	}
	broken := inspectDataset(file[:len(file)-1])
	if len(broken.Errors) == 0 {
		t.Fatal("truncated dataset was not reported")
	}
}
