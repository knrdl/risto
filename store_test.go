package main

import (
	"os"
	"reflect"
	"testing"
)

func TestNormalizeRemovesExactDuplicates(t *testing.T) {
	items := []string{"a", "A", "a", "B", "A"}

	got := normalize(items)
	want := []string{"a", "A", "B"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalize() = %#v, want %#v", got, want)
	}
}

func TestGetFavoritesReturnsEmptyMapForNull(t *testing.T) {
	store := NewStore(t.TempDir())
	if err := writeTestFile(store.favPath, "null"); err != nil {
		t.Fatal(err)
	}

	got, err := store.GetFavorites()
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("GetFavorites() returned nil, want an empty map")
	}
	if len(got) != 0 {
		t.Fatalf("GetFavorites() = %#v, want empty map", got)
	}
}

func writeTestFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}
