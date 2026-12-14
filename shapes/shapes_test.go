package shapes

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestShapesAreaAndPerimeter(t *testing.T) {
	tests := []struct {
		name      string
		shape     Shape
		wantArea  float64
		wantPerim float64
	}{
		{
			name:      "Rectangle 3x4",
			shape:     Rectangle{Width: 3, Height: 4},
			wantArea:  12.0,
			wantPerim: 14.0,
		},
		{
			name:      "Circle r=1",
			shape:     Circle{Radius: 1},
			wantArea:  math.Pi,
			wantPerim: 2 * math.Pi,
		},
		{
			name:      "Square s=2",
			shape:     Square{Side: 2},
			wantArea:  4.0,
			wantPerim: 8.0,
		},
		{
			name:      "Triangle 3-4-5",
			shape:     Triangle{SideA: 3, SideB: 4, SideC: 5},
			wantArea:  6.0,
			wantPerim: 12.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.Area(); !almostEqual(got, tc.wantArea, 1e-6) {
				t.Errorf("Area() = %.6f, want %.6f", got, tc.wantArea)
			}
			if got := tc.shape.Perimeter(); !almostEqual(got, tc.wantPerim, 1e-6) {
				t.Errorf("Perimeter() = %.6f, want %.6f", got, tc.wantPerim)
			}
		})
	}
}

func TestInvalidTriangleAreaIsZero(t *testing.T) {
	tri := Triangle{SideA: 1, SideB: 2, SideC: 10}
	if got := tri.Area(); got != 0 {
		t.Fatalf("expected 0 for degenerate/invalid triangle, got %v", got)
	}
}
