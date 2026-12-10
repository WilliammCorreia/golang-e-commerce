package api

import (
	"net/http/httptest"
	"testing"
)

func TestPathID(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		wantID int64
		wantOK bool
	}{
		{"nombre", "67", 67, true},
		{"lettre", "abc", 0, false},
		{"vide", "", 0, false},
		{"nombre à virgule", "6.7", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/admin/users/sixseven", nil)
			r.SetPathValue("id", tt.value)

			id, ok := pathID(r)
			if id != tt.wantID || ok != tt.wantOK {
				t.Errorf("pathID(%q) = (%d, %v), attendu (%d, %v)", tt.value, id, ok, tt.wantID, tt.wantOK)
			}
		})
	}
}
