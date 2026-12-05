package main

import (
	"reflect"
	"testing"
)

func TestNormalizeScanExtensions(t *testing.T) {
	got, err := normalizeScanExtensions([]string{".PDF", "docx", "pdf"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"docx", "pdf"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeScanExtensions() = %v, want %v", got, want)
	}
}

func TestNormalizeScanExtensionsRejectsInvalidSelection(t *testing.T) {
	for _, extensions := range [][]string{nil, {}, {"txt"}} {
		if _, err := normalizeScanExtensions(extensions); err == nil {
			t.Errorf("normalizeScanExtensions(%v) expected an error", extensions)
		}
	}
}
