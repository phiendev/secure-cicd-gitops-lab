package valueobject_test

import (
	"errors"
	"testing"

	"github.com/phiendev/secure-cicd-gitops-lab/internal/domain/valueobject"
)

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    valueobject.Severity
		wantErr bool
	}{
		{"normalizes case and spaces", "  HIGH ", valueobject.SeverityHigh, false},
		{"accepts critical", "critical", valueobject.SeverityCritical, false},
		{"rejects unknown", "urgent", "", true},
		{"rejects empty", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.ParseSeverity(tt.input)
			if tt.wantErr {
				if !errors.Is(err, valueobject.ErrInvalidSeverity) {
					t.Fatalf("ParseSeverity() error = %v, want ErrInvalidSeverity", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseSeverity() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("ParseSeverity() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSeverityIsAtLeast(t *testing.T) {
	tests := []struct {
		name string
		s    valueobject.Severity
		min  valueobject.Severity
		want bool
	}{
		{"critical is at least high", valueobject.SeverityCritical, valueobject.SeverityHigh, true},
		{"high is at least high", valueobject.SeverityHigh, valueobject.SeverityHigh, true},
		{"medium is below high", valueobject.SeverityMedium, valueobject.SeverityHigh, false},
		{"info is at least info", valueobject.SeverityInfo, valueobject.SeverityInfo, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.IsAtLeast(tt.min); got != tt.want {
				t.Errorf("%q.IsAtLeast(%q) = %v, want %v", tt.s, tt.min, got, tt.want)
			}
		})
	}
}
