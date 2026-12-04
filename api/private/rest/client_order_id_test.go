package rest

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_validateClientOrderID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "alphanumeric", id: "abc123", wantErr: false},
		{name: "uuid without hyphens", id: "0f8fad5bd9cb469fa16570867728950e", wantErr: false},
		{name: "36 characters", id: strings.Repeat("a", 36), wantErr: false},
		{name: "empty", id: "", wantErr: true},
		{name: "37 characters", id: strings.Repeat("a", 37), wantErr: true},
		{name: "uuid with hyphens", id: "0f8fad5b-d9cb-469f-a165-70867728950e", wantErr: true},
		{name: "non ascii", id: "注文1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClientOrderID(tt.id)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
