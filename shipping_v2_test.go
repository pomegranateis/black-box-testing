// shipping_v2_test.go
package shipping

import (
	"math"
	"strings"
	"testing"
)

func TestCalculateShippingFee_V2(t *testing.T) {
	testCases := []struct {
		name        string
		weight      float64
		zone        string
		insured     bool
		expectedFee float64
		expectError bool
		errorText   string
	}{
		// === EQUIVALENCE PARTITIONING TESTS ===
		
		// P1: Invalid Weight - Too Small
		{
			name:        "P1: Negative weight",
			weight:      -5,
			zone:        "Domestic",
			insured:     false,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid weight",
		},
		{
			name:        "P1: Zero weight",
			weight:      0,
			zone:        "International",
			insured:     true,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid weight",
		},
		
		// P2: Valid Weight - Standard Package (0 < weight <= 10)
		{
			name:        "P2: Standard package, no insurance",
			weight:      5,
			zone:        "Domestic",
			insured:     false,
			expectedFee: 5.0, // Base: $5, Heavy: $0, Insurance: $0
			expectError: false,
		},
		{
			name:        "P2: Standard package, with insurance",
			weight:      8,
			zone:        "International",
			insured:     true,
			expectedFee: 20.3, // Base: $20, Heavy: $0, Insurance: $20 * 0.015 = $0.3
			expectError: false,
		},
		
		// P3: Valid Weight - Heavy Package (10 < weight <= 50)
		{
			name:        "P3: Heavy package, no insurance",
			weight:      25,
			zone:        "Express",
			insured:     false,
			expectedFee: 37.5, // Base: $30, Heavy: $7.5, Insurance: $0
			expectError: false,
		},
		{
			name:        "P3: Heavy package, with insurance",
			weight:      20,
			zone:        "Domestic",
			insured:     true,
			expectedFee: 12.6875, // Base: $5, Heavy: $7.5, Insurance: $12.5 * 0.015 = $0.1875
			expectError: false,
		},
		
		// P4: Invalid Weight - Too Large
		{
			name:        "P4: Weight too large",
			weight:      75,
			zone:        "Express",
			insured:     false,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid weight",
		},
		
		// P6: Invalid Zone
		{
			name:        "P6: Invalid zone",
			weight:      10,
			zone:        "Local",
			insured:     false,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid zone",
		},
		{
			name:        "P6: Case sensitive zone",
			weight:      15,
			zone:        "domestic", // lowercase
			insured:     true,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid zone",
		},
		{
			name:        "P6: Empty zone",
			weight:      5,
			zone:        "",
			insured:     false,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid zone",
		},
		
		// === BOUNDARY VALUE ANALYSIS TESTS ===
		
		// Lower Boundary (around 0)
		{
			name:        "BVA: Weight at lower boundary - invalid",
			weight:      0,
			zone:        "Domestic",
			insured:     false,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid weight",
		},
		{
			name:        "BVA: Weight just above lower boundary - valid",
			weight:      0.1,
			zone:        "Domestic",
			insured:     false,
			expectedFee: 5.0, // Standard package
			expectError: false,
		},
		
		// Mid Boundary (around 10)
		{
			name:        "BVA: Weight at 10kg - Standard package",
			weight:      10,
			zone:        "International",
			insured:     false,
			expectedFee: 20.0, // No heavy surcharge
			expectError: false,
		},
		{
			name:        "BVA: Weight just above 10kg - Heavy package",
			weight:      10.1,
			zone:        "International",
			insured:     false,
			expectedFee: 27.5, // Base: $20, Heavy: $7.5
			expectError: false,
		},
		
		// Upper Boundary (around 50)
		{
			name:        "BVA: Weight at upper boundary - valid",
			weight:      50,
			zone:        "Express",
			insured:     false,
			expectedFee: 37.5, // Base: $30, Heavy: $7.5
			expectError: false,
		},
		{
			name:        "BVA: Weight just above upper boundary - invalid",
			weight:      50.1,
			zone:        "Express",
			insured:     true,
			expectedFee: 0,
			expectError: true,
			errorText:   "invalid weight",
		},
		
		// === COMPREHENSIVE COMBINATION TESTS ===
		
		// Test all valid zones with same conditions
		{
			name:        "All zones: Domestic with heavy + insurance",
			weight:      15,
			zone:        "Domestic",
			insured:     true,
			expectedFee: 12.6875, // Base: $5, Heavy: $7.5, Insurance: $12.5 * 0.015
			expectError: false,
		},
		{
			name:        "All zones: International with heavy + insurance",
			weight:      15,
			zone:        "International",
			insured:     true,
			expectedFee: 27.9125, // Base: $20, Heavy: $7.5, Insurance: $27.5 * 0.015
			expectError: false,
		},
		{
			name:        "All zones: Express with heavy + insurance",
			weight:      15,
			zone:        "Express",
			insured:     true,
			expectedFee: 38.0625, // Base: $30, Heavy: $7.5, Insurance: $37.5 * 0.015
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fee, err := CalculateShippingFee(tc.weight, tc.zone, tc.insured)

			// Check error expectations
			if tc.expectError {
				if err == nil {
					t.Errorf("Expected an error, but got nil")
				} else if tc.errorText != "" && !strings.Contains(err.Error(), tc.errorText) {
					t.Errorf("Expected error containing '%s', but got '%s'", tc.errorText, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, but got: %v", err)
				}
				// Check fee calculation (with small tolerance for floating point comparison)
				if math.Abs(fee-tc.expectedFee) > 0.0001 {
					t.Errorf("Expected fee %.4f, but got %.4f", tc.expectedFee, fee)
				}
			}
		})
	}
}