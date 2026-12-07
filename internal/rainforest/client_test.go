package rainforest

import "testing"

func TestAvailabilityAllowsPurchase(t *testing.T) {
	tests := []struct {
		name             string
		availabilityType string
		price            float64
		want             bool
	}{
		{
			name:             "in_stock with price",
			availabilityType: "in_stock",
			price:            49.99,
			want:             true,
		},
		{
			name:             "empty availability with price (new behavior)",
			availabilityType: "",
			price:            49.99,
			want:             true,
		},
		{
			name:             "missing label with price (new behavior)",
			availabilityType: "   ",
			price:            29.99,
			want:             true,
		},
		{
			name:             "out_of_stock",
			availabilityType: "out_of_stock",
			price:            49.99,
			want:             false,
		},
		{
			name:             "Out of stock (mixed case)",
			availabilityType: "Out of stock",
			price:            49.99,
			want:             false,
		},
		{
			name:             "unavailable",
			availabilityType: "unavailable",
			price:            49.99,
			want:             false,
		},
		{
			name:             "Currently unavailable",
			availabilityType: "Currently unavailable",
			price:            49.99,
			want:             false,
		},
		{
			name:             "temporarily unavailable",
			availabilityType: "temporarily unavailable",
			price:            49.99,
			want:             false,
		},
		{
			name:             "discontinued",
			availabilityType: "discontinued",
			price:            49.99,
			want:             false,
		},
		{
			name:             "no price regardless of availability",
			availabilityType: "in_stock",
			price:            0,
			want:             false,
		},
		{
			name:             "negative price",
			availabilityType: "in_stock",
			price:            -10,
			want:             false,
		},
		{
			name:             "unknown availability with price (should allow)",
			availabilityType: "Available soon",
			price:            79.99,
			want:             true,
		},
		{
			name:             "in stock variation with price",
			availabilityType: "In Stock",
			price:            99.99,
			want:             true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := availabilityAllowsPurchase(tt.availabilityType, tt.price)
			if got != tt.want {
				t.Errorf("availabilityAllowsPurchase(%q, %f) = %v, want %v",
					tt.availabilityType, tt.price, got, tt.want)
			}
		})
	}
}
