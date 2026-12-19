package phonebook

type Contact struct {
	Name  string
	Phone string
}

func Search(book []Contact, name string) []Contact {
	results := make([]Contact, 0, len(book))
	for _, contact := range book {
		if contact.Name == name {
			results = append(results, contact)
		}
	}
	return results
}
