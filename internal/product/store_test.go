package product

import "testing"

func TestSlugify(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Yogur Fresa", "yogur-fresa"},
		{"Ñandú Ácido", "nandu-acido"},
		{"Café", "cafe"},
		{"mora", "mora"},
		{"Mango Biche", "mango-biche"},
	}

	for _, tc := range cases {
		if got := slugify(tc.in); got != tc.want {
			t.Errorf("slugify(%q) = %q, se esperaba %q", tc.in, got, tc.want)
		}
	}
}