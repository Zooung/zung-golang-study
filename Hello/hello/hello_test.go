package hello

import "testing"

func TestHello(t *testing.T) {
	expectedResult := "Hello, World!"
	result := Hello()
	if result != expectedResult {
		t.Errorf("Hello() returned %q, expected %q", result, expectedResult)
	}
}
