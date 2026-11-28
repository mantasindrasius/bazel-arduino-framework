package boardgen

import (
	"reflect"
	"testing"
)

// --list-boards lists boards.txt board ids in file order, not variants/ folders.
func TestListBoards(t *testing.T) {
	got, err := ListBoards("testdata/core_1x")
	if err != nil {
		t.Fatalf("ListBoards: %v", err)
	}
	want := []Board{
		{ID: "esp32", Name: "ESP32 Dev Module", Variant: "esp32"},
		{ID: "boardA", Name: "Board A", Variant: "shared_variant"},
		{ID: "boardB", Name: "Board B", Variant: "shared_variant"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ListBoards:\n got %+v\nwant %+v", got, want)
	}
}
