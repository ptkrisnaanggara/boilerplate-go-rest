package helpers

import "encoding/json"

// ToJSON converts an interface to a JSON string. Returns an empty string if it fails.
func ToJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
