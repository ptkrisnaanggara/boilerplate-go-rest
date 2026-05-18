package helpers

import "testing"

func TestToJSON(t *testing.T) {
	// Struct
	data := struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}{"John", 30}

	result := ToJSON(data)
	expected := `{"name":"John","age":30}`
	if result != expected {
		t.Errorf("got %s, want %s", result, expected)
	}

	// Map
	m := map[string]interface{}{"key": "value", "num": 42}
	result = ToJSON(m)
	if result == "" {
		t.Error("ToJSON(map) returned empty string")
	}

	// Nil
	result = ToJSON(nil)
	if result != "null" {
		t.Errorf("got %s, want null", result)
	}

	// Unmarshalable type (channel)
	ch := make(chan int)
	result = ToJSON(ch)
	if result != "" {
		t.Errorf("got %s, want empty string for unmarshalable type", result)
	}
}
