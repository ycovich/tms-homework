package phonebook

import (
	"reflect"
	"testing"
)

func TestSearchExample(t *testing.T) {
	first := Contact{Name: "Иван", Phone: "000-001"}
	last := Contact{Name: "Иван", Phone: "000-003"}
	book := []Contact{first, {Name: "Анна", Phone: "000-002"}, {Name: "иван", Phone: "000-004"}, last, first}
	want := []Contact{first, last, first}
	if got := Search(book, "Иван"); !reflect.DeepEqual(got, want) {
		t.Fatalf("Search = %v; want %v", got, want)
	}
	if got := Search(book, "Олег"); len(got) != 0 {
		t.Fatalf("Search with no matches = %v; want an empty result", got)
	}
}

var searchResult []Contact

func BenchmarkSearch(b *testing.B) {
	book := make([]Contact, 100_000)
	for i := range book {
		book[i] = Contact{Name: "Анна", Phone: "000-000"}
	}
	book[100] = Contact{Name: "Иван", Phone: "000-001"}
	book[50_000] = Contact{Name: "Иван", Phone: "000-002"}
	book[99_999] = Contact{Name: "Иван", Phone: "000-003"}

	for b.Loop() {
		searchResult = Search(book, "Иван")
	}
}
