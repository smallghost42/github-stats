package template

import "testing"

func TestFill(t *testing.T) {
	values := map[string]Value{
		"name":  Str("Ada"),
		"stars": Int(1234567),
		"small": Int(42),
	}
	tests := []struct {
		name    string
		tmpl    string
		want    string
		wantErr bool
	}{
		{"basic", "{{ name }} has {{ stars }} stars", "Ada has 1,234,567 stars", false},
		{"no spaces", "{{stars}}", "1,234,567", false},
		{"multiple", "{{small}}/{{small}}", "42/42", false},
		{"unclosed", "a {{ name", "a {{ name", false},
		{"no placeholder", "plain", "plain", false},
		{"unknown", "{{ nope }}", "", true},
		{"invalid name", "{{name!}}", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Fill(tt.tmpl, values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Fill() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Fill() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestThousands(t *testing.T) {
	tests := map[uint64]string{
		0:          "0",
		7:          "7",
		999:        "999",
		1000:       "1,000",
		1234:       "1,234",
		1234567:    "1,234,567",
		1000000000: "1,000,000,000",
	}
	for n, want := range tests {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}
