package service

import (
	"testing"

	"github.com/google/uuid"
)

func TestAsUUID(t *testing.T) {
	want := uuid.MustParse("561e303b-23bb-463b-a878-af3b47e8c629")

	tests := []struct {
		name  string
		input any
	}{
		{
			name:  "trimmed string",
			input: " 561e303b-23bb-463b-a878-af3b47e8c629 ",
		},
		{
			name: "wrapped map any",
			input: map[string]any{
				"id": "561e303b-23bb-463b-a878-af3b47e8c629",
			},
		},
		{
			name: "wrapped map nested value",
			input: map[string]any{
				"value": map[string]any{
					"id": "561e303b-23bb-463b-a878-af3b47e8c629",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := asUUID(tt.input)
			if err != nil {
				t.Fatalf("asUUID(%v) error = %v", tt.input, err)
			}
			if got != want {
				t.Fatalf("asUUID(%v) = %s, want %s", tt.input, got, want)
			}
		})
	}
}
