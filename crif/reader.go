package crif

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
)

func parseStructString(parts []string, out interface{}) error {
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return errors.New("out must be a non-nil pointer")
	}

	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return errors.New("out must point to a struct")
	}
	if len(parts)-1 != v.NumField() {
		return fmt.Errorf("number of parts %d does not match struct fields %d", len(parts), v.NumField())
	}
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.CanSet() && field.Kind() == reflect.String {
			field.SetString(parts[i+1])
		}
	}

	return nil
}
func ParseLine(line string) (Record, error) {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, errors.New("empty line")
	}

	parts := strings.Split(line, "|")
	if len(parts) < 2 {
		return nil, errors.New("invalid record")
	}

	header := Header{}
	client := Client{}
	contract := Contract{}
	footer := Footer{}

	switch parts[0] {
	case RecordClient:
		err := parseStructString(parts, &client)
		return client, err
	case RecordContract:
		err := parseStructString(parts, &contract)
		return contract, err
	case RecordHeader:
		err := parseStructString(parts, &header)
		return header, err
	case RecordFooter:
		err := parseStructString(parts, &footer)
		return footer, err
	default:
		return nil, fmt.Errorf("unknown record type: %s", parts[0])
	}
}

func ReadRecords(filename string) ([]Record, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	records := make([]Record, 0, 128)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		rec, err := ParseLine(scanner.Text())
		if err != nil {
			return nil, err
		}
		records = append(records, rec)
	}

	return records, scanner.Err()
}
