//go:build windows

package integration

import (
	"reflect"
	"testing"
)

func TestDecodeWindowsServicePortRecords(t *testing.T) {
	output := `[{ "name": "elasticsearch-9200", "ports": "9200,9301" }, { "name": "MySQL91", "ports": "33060,3306,3306" }, { "name": "stopped", "ports": "" }]`
	records, err := decodeWindowsServicePortRecords(output)
	if err != nil {
		t.Fatalf("decodeWindowsServicePortRecords() error = %v", err)
	}
	if len(records) != 3 || records[0].Name != "elasticsearch-9200" || records[1].Ports != "33060,3306,3306" {
		t.Fatalf("unexpected records: %#v", records)
	}
}

func TestDecodeWindowsServicePortRecordObject(t *testing.T) {
	output := "WARNING: something\n{\"name\":\"OracleServiceORCL1\",\"ports\":\"2073\"}"
	records, err := decodeWindowsServicePortRecords(output)
	if err != nil {
		t.Fatalf("decodeWindowsServicePortRecords() error = %v", err)
	}
	if len(records) != 1 || records[0].Name != "OracleServiceORCL1" || records[0].Ports != "2073" {
		t.Fatalf("unexpected records: %#v", records)
	}
}

func TestParseWindowsServicePortList(t *testing.T) {
	got := parseWindowsServicePortList(" 9301, 9200, 9301, invalid, 70000, 0 ")
	want := []string{"9200", "9301"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseWindowsServicePortList() = %#v, want %#v", got, want)
	}
}
