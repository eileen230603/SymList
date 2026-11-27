package mwl

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"

	"symphony-worklist/backend/models"
)

const (
	itemTag          = 0xfffee000
	itemEnd          = 0xfffee00d
	sequenceEnd      = 0xfffee0dd
	undefinedLength  = 0xffffffff
	maxWorklistBytes = 1 << 20
)

type Element struct {
	Tag     string      `json:"tag"`
	Keyword string      `json:"keyword,omitempty"`
	VR      string      `json:"vr"`
	VM      string      `json:"vm,omitempty"`
	Value   *string     `json:"value,omitempty"`
	Items   [][]Element `json:"items,omitempty"`
	field   string
}

type InspectionIssue struct {
	Tag     string `json:"tag,omitempty"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

type Inspection struct {
	Elements []Element         `json:"elements"`
	Errors   []InspectionIssue `json:"errors"`
}

func (i Inspection) Text(field string) string {
	for _, element := range i.Elements {
		if element.field == field && element.Value != nil {
			return *element.Value
		}
	}
	return ""
}

func InspectProcedure(root, aet, accession string) (Inspection, error) {
	dir, err := worklistDir(root, aet)
	if err != nil {
		return Inspection{}, err
	}
	file, err := os.Open(procedurePath(dir, accession))
	if err != nil {
		return Inspection{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxWorklistBytes+1))
	if err != nil {
		return Inspection{}, err
	}
	return inspectDataset(data), nil
}

type reader struct {
	data   []byte
	offset int
}

type header struct {
	number uint32
	vr     string
	length uint32
}

func (r *reader) number() uint32 {
	return uint32(binary.LittleEndian.Uint16(r.data[r.offset:]))<<16 | uint32(binary.LittleEndian.Uint16(r.data[r.offset+2:]))
}

func (r *reader) header(limit int) (header, error) {
	if limit-r.offset < 8 {
		return header{}, fmt.Errorf("truncated DICOM element at byte %d", r.offset)
	}
	start := r.offset
	h := header{number: r.number()}
	r.offset += 8
	if h.number>>16 == 0xfffe {
		h.length = binary.LittleEndian.Uint32(r.data[start+4:])
		return h, nil
	}
	h.vr = string(r.data[start+4 : start+6])
	if len(h.vr) != 2 || h.vr[0] < 'A' || h.vr[0] > 'Z' || h.vr[1] < 'A' || h.vr[1] > 'Z' {
		return h, fmt.Errorf("invalid explicit VR at byte %d", start)
	}
	if longExplicitVR(h.vr) {
		if limit-r.offset < 4 || r.data[start+6] != 0 || r.data[start+7] != 0 {
			return h, fmt.Errorf("invalid explicit VR length at byte %d", start)
		}
		h.length = binary.LittleEndian.Uint32(r.data[r.offset:])
		r.offset += 4
	} else {
		h.length = uint32(binary.LittleEndian.Uint16(r.data[start+6:]))
	}
	return h, nil
}

func (r *reader) valueEnd(length uint32, limit int) (int, error) {
	if r.offset > limit || length == undefinedLength || length%2 != 0 || uint64(length) > uint64(limit-r.offset) {
		return 0, fmt.Errorf("invalid DICOM value length at byte %d", r.offset)
	}
	return r.offset + int(length), nil
}

func (r *reader) fileMeta() error {
	if len(r.data) < 132 || string(r.data[128:132]) != "DICM" {
		return fmt.Errorf("invalid DICOM Part 10 header")
	}
	r.offset = 132
	syntax := ""
	for len(r.data)-r.offset >= 4 && r.number()>>16 == 2 {
		h, err := r.header(len(r.data))
		if err != nil {
			return err
		}
		end, err := r.valueEnd(h.length, len(r.data))
		if err != nil {
			return err
		}
		if h.number == 0x00020010 {
			syntax = strings.TrimRight(string(r.data[r.offset:end]), "\x00")
		}
		r.offset = end
	}
	if syntax != explicitLittleEndian {
		return fmt.Errorf("expected Explicit VR Little Endian transfer syntax")
	}
	return nil
}

func (r *reader) dataset(limit int, stop uint32, depth int) ([]Element, error) {
	elements := []Element{}
	if depth > 16 {
		return elements, fmt.Errorf("DICOM sequence nesting exceeds inspection limit")
	}
	for r.offset < limit {
		h, err := r.header(limit)
		if err != nil {
			return elements, err
		}
		if h.number>>16 == 0xfffe {
			if stop != 0 && h.number == stop && h.length == 0 {
				return elements, nil
			}
			return elements, fmt.Errorf("unexpected DICOM item marker at byte %d", r.offset-8)
		}
		field := models.FieldForTag(h.number)
		definition := models.DICOMTags[field]
		element := Element{Tag: (models.DICOMTag{Number: h.number}).String(), Keyword: definition.Name, VR: h.vr, VM: definition.VM, field: field}
		if h.vr == "SQ" {
			element.Items, err = r.sequence(h.length, limit, depth)
		} else {
			var end int
			end, err = r.valueEnd(h.length, limit)
			if err == nil {
				value := displayValue(h.vr, r.data[r.offset:end])
				element.Value = &value
				r.offset = end
			}
		}
		elements = append(elements, element)
		if err != nil {
			return elements, fmt.Errorf("%s: %w", element.Tag, err)
		}
	}
	if stop != 0 {
		return elements, fmt.Errorf("missing DICOM item delimiter")
	}
	return elements, nil
}

func (r *reader) sequence(length uint32, limit, depth int) ([][]Element, error) {
	items := [][]Element{}
	undefined := length == undefinedLength
	if !undefined {
		end, err := r.valueEnd(length, limit)
		if err != nil {
			return items, err
		}
		limit = end
	}
	for r.offset < limit {
		h, err := r.header(limit)
		if err != nil {
			return items, err
		}
		if undefined && h.number == sequenceEnd && h.length == 0 {
			return items, nil
		}
		if h.number != itemTag {
			return items, fmt.Errorf("expected a DICOM sequence item")
		}
		if h.length == undefinedLength {
			var item []Element
			item, err = r.dataset(limit, itemEnd, depth+1)
			items = append(items, item)
		} else {
			var end int
			end, err = r.valueEnd(h.length, limit)
			if err == nil {
				var item []Element
				item, err = r.dataset(end, 0, depth+1)
				items = append(items, item)
			}
		}
		if err != nil {
			return items, err
		}
	}
	if undefined {
		return items, fmt.Errorf("missing DICOM sequence delimiter")
	}
	return items, nil
}

func displayValue(vr string, data []byte) string {
	switch vr {
	case "UI":
		return strings.TrimSuffix(string(data), "\x00")
	case "AE", "AS", "CS", "DA", "DS", "DT", "IS", "LO", "LT", "PN", "SH", "ST", "TM", "UC", "UR", "UT":
		return strings.TrimRight(string(data), " ")
	default:
		if len(data) > 32 {
			return "0x" + hex.EncodeToString(data[:32]) + "…"
		}
		return "0x" + hex.EncodeToString(data)
	}
}

func inspectDataset(data []byte) Inspection {
	result := Inspection{Elements: []Element{}, Errors: []InspectionIssue{}}
	if len(data) > maxWorklistBytes {
		result.Errors = append(result.Errors, InspectionIssue{Message: "Worklist exceeds inspection size limit"})
		return result
	}
	r := reader{data: data}
	err := r.fileMeta()
	if err == nil {
		result.Elements, err = r.dataset(len(data), 0, 0)
	}
	if err != nil {
		result.Errors = append(result.Errors, InspectionIssue{Message: err.Error()})
		return result
	}
	result.validate(result.Elements, "", "")
	result.validateDateOrder()
	sort.SliceStable(result.Errors, func(a, b int) bool { return result.Errors[a].Path < result.Errors[b].Path })
	return result
}

func (i *Inspection) validate(elements []Element, parent, prefix string) {
	seen := make(map[string]Element, len(elements))
	previous := ""
	for _, element := range elements {
		name := element.Keyword
		if name == "" {
			name = element.Tag
		}
		path := prefix + name
		if previous > element.Tag {
			i.Errors = append(i.Errors, InspectionIssue{element.Tag, path, "elements are not in ascending tag order"})
		}
		previous = element.Tag
		definition, known := models.DICOMTags[element.field]
		if _, exists := seen[element.Tag]; exists {
			i.Errors = append(i.Errors, InspectionIssue{element.Tag, path, "duplicate element"})
		}
		seen[element.Tag] = element
		if known {
			report := func(message string) { i.Errors = append(i.Errors, InspectionIssue{element.Tag, path, message}) }
			if !validParent(definition, parent) {
				report("element is outside its Worklist sequence")
			}
			if element.VR != definition.VR {
				report("expected VR " + definition.VR + ", read " + element.VR)
			} else if element.VR == "SQ" {
				if len(element.Items) < definition.MinItems || (definition.MaxItems > 0 && len(element.Items) > definition.MaxItems) {
					report("invalid number of sequence items")
				}
			} else if element.Value != nil {
				values := []string{*element.Value}
				if definition.VM == "1-n" {
					values = strings.Split(*element.Value, `\`)
				} else if strings.Contains(*element.Value, `\`) {
					report("multiple values are not permitted by VM 1")
					values = nil
				}
				for _, value := range values {
					if err := models.ValidateValue(element.field, value, definition.Presence == "1" || len(values) > 1); err != nil {
						report(err.Message)
					}
				}
			}
		}
		for index, item := range element.Items {
			childParent := element.field
			if childParent == "" {
				childParent = element.Tag
			}
			i.validate(item, childParent, fmt.Sprintf("%s[%d].", path, index+1))
		}
	}
	for field, tag := range models.DICOMTags {
		if !validParent(tag, parent) {
			continue
		}
		element, exists := seen[tag.String()]
		if !exists && (tag.Presence == "1" || tag.Presence == "2") {
			i.Errors = append(i.Errors, InspectionIssue{tag.String(), prefix + tag.Name, "missing Worklist element"})
		}
		if tag.Alternative != "" {
			backup := seen[models.DICOMTags[tag.Alternative].String()]
			if err := models.ValidateAlternative(field, element.Value != nil && *element.Value != "", len(backup.Items) > 0); err != nil {
				i.Errors = append(i.Errors, InspectionIssue{tag.String(), prefix + tag.Name, err.Message})
			}
		}
	}
}

func (i *Inspection) validateDateOrder() {
	value := func(elements []Element, field string) string {
		for _, element := range elements {
			if element.field == field && element.Value != nil && models.ValidateValue(field, *element.Value, true) == nil {
				return *element.Value
			}
		}
		return ""
	}
	birth := value(i.Elements, "birthDate")
	for _, element := range i.Elements {
		if element.field == "scheduledProcedureStepSequence" && len(element.Items) == 1 {
			if err := models.ValidateDateOrder(birth, value(element.Items[0], "scheduledDate")); err != nil {
				tag := models.DICOMTags[err.Field]
				i.Errors = append(i.Errors, InspectionIssue{tag.String(), tag.Name, err.Message})
			}
		}
	}
}

func validParent(definition models.DICOMTag, parent string) bool {
	if parent == "" {
		return len(definition.Sequences) == 0
	}
	return slices.Contains(definition.Sequences, parent)
}
