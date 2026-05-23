package service

import "testing"

func TestParseStartStepIndex(t *testing.T) {
	tests := []struct {
		name      string
		stepID    string
		stepCount int
		want      int
		wantErr   bool
	}{
		{name: "beginning", stepCount: 3, want: 0},
		{name: "selected step", stepID: "step_3", stepCount: 4, want: 2},
		{name: "bad format", stepID: "node_2", stepCount: 4, wantErr: true},
		{name: "out of range", stepID: "step_5", stepCount: 4, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseStartStepIndex(tt.stepID, tt.stepCount)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseStartStepIndex() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("parseStartStepIndex() = %d, want %d", got, tt.want)
			}
		})
	}
}
