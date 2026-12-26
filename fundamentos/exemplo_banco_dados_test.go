package fundamentos

import "testing"

func TestAdd(t *testing.T) {
	expected := 5

	result := Add(2, 3)

	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}

}

func TestAdd_parametrizados(t *testing.T) {

	cenarios := []struct {
		a, b     int
		expected int
	}{
		{
			a:        2,
			b:        3,
			expected: 5,
		},
		{
			a:        100,
			b:        501,
			expected: 601,
		},
	}

	for _, c := range cenarios {
		result := Add(c.a, c.b)
		if result != c.expected {
			t.Errorf("Expected %d, got %d", c.expected, result)
		}
	}

}
