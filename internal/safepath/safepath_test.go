package safepath

import "testing"

func TestArchive(t *testing.T) {
	tests := []struct {
		name string
		want string
		ok   bool
	}{
		{"addon/file.lua", "addon/file.lua", true},
		{"addon/./file.lua", "addon/file.lua", true},
		{"../evil", "", false},
		{"addon/../../evil", "", false},
		{"/etc/passwd", "", false},
		{`addon\..\evil`, "", false},
		{"addon/\x00evil", "", false},
		{"", "", false},
		{".", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := Archive(tt.name)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("Archive(%q) = %q, %v; want %q, %v", tt.name, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestName(t *testing.T) {
	for _, name := range []string{"WeakAuras", "Addon-1.0", ".cure"} {
		if !Name(name) {
			t.Errorf("Name(%q) = false", name)
		}
	}
	for _, name := range []string{"", ".", "..", "../evil", `..\evil`, "a/b", `a\b`, "C:", "NUL", "a\x00b"} {
		if Name(name) {
			t.Errorf("Name(%q) = true", name)
		}
	}
}
