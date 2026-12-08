package service

import "testing"

func TestCalculateSageMakerBilledSeconds(t *testing.T) {
	maxRuntime := int64(100)
	tests := []struct {
		name                      string
		exec, duration, cpElapsed float64
		maxRuntime                *int64
		want                      int64
	}{
		{name: "normal", exec: 3.2, duration: 10, cpElapsed: 20, want: 4},
		{name: "clamp cp elapsed", exec: 5, duration: 10, cpElapsed: 2.1, want: 3},
		{name: "clamp duration", exec: 8, duration: 4.2, cpElapsed: 20, want: 5},
		{name: "clamp max runtime", exec: 200, duration: 300, cpElapsed: 400, maxRuntime: &maxRuntime, want: 101},
		{name: "zero minimum", exec: 0, duration: 10, cpElapsed: 20, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateSageMakerBilledSeconds(tt.exec, tt.duration, tt.cpElapsed, tt.maxRuntime)
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
