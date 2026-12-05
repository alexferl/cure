package main

import "testing"

func TestBuildVersion(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{
			name:   "double quoted",
			config: "version: '3'\n\ninfo:\n  companyName: \"alexferl\"\n  version: \"0.1.0\"\n",
			want:   "0.1.0",
		},
		{
			name:   "single quoted",
			config: "info:\n  version: '1.2.3'\n",
			want:   "1.2.3",
		},
		{
			name:   "missing version",
			config: "info:\n  companyName: \"alexferl\"\n",
			want:   "dev",
		},
		{
			name:   "ignores later sections",
			config: "info:\n  companyName: \"alexferl\"\nother:\n  version: \"9.9.9\"\n",
			want:   "dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildVersion([]byte(tt.config)); got != tt.want {
				t.Fatalf("buildVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
