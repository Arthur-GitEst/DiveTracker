package diver

import "testing"

func TestIsCPFValid(t *testing.T) {
	cases := []struct {
		name, in string
		want     bool
	}{
		{"repeated digits", "000.000.000-00", false},
		{"non-numerical digits", "ABC.839.447-04", false},
		{"invalid first check digit", "885.083.407-20", false},
		{"invalid second check digit", "885.083.407-12", false},
		{"wrong length", "885.083-12", false},
		{"valid cpf", "885.083.407-10", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsCPFValid(tc.in); got != tc.want {
				t.Errorf("IsCPFValid(%q) = %t, want %t", tc.in, got, tc.want)
			}
		})
	}

}
