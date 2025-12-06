package main

import (
	"testing"
)

type instruction struct {
	direction string
	amount    int
}

func TestDial_Turn(t *testing.T) {
	tests := []struct {
		name     string
		sequence []instruction
		want     int
	}{
		{
			name: "success",
			sequence: []instruction{
				{direction: "L", amount: 68},
				{direction: "L", amount: 30},
				{direction: "R", amount: 48},
				{direction: "L", amount: 5},
				{direction: "R", amount: 60},
				{direction: "L", amount: 55},
				{direction: "L", amount: 1},
				{direction: "L", amount: 99},
				{direction: "R", amount: 14},
				{direction: "L", amount: 82},
			},
			want: 32,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Dial{Count: 50}
			for _, step := range tt.sequence {
				d.Turn(step.direction, step.amount)
			}
			if tt.want != d.Count {
				t.Fatalf("wanted %d, got %d", tt.want, d.Count)
			}
		})
	}
}
