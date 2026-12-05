package source

import "testing"

func TestFetchPREntryRejectsInvalidNumber(t *testing.T) {
	_, err := FetchPREntry("/tmp", "")
	if err == nil {
		t.Fatal("empty")
	}
	_, err = FetchPREntry("/tmp", "abc")
	if err == nil {
		t.Fatal("non-numeric")
	}
}
