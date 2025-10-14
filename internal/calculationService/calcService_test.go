package calculationService

import "testing"

func TestCalculateExpression(t *testing.T) {
	service := &calcService{}

	tests := []struct {
		expression string
		expected   string
	}{
		{"4+9", "13"},
		{"9*3", "27"},
		{"58/2", "29"},
	}

	for _, tt := range tests {
		result, err := service.calculateExpression(tt.expression)
		if err != nil {
			t.Errorf("Excepted no error, got %v", err)
		}
		if result != tt.expected {
			t.Errorf("For expression %s, expected %s but got %s", tt.expression, tt.expected, result)
		}
	}
}
