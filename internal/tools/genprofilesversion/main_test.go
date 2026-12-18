// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    string
		wantErr bool
	}{
		{
			name: "single digit",
			src:  "syntax = \"proto3\";\n// Current OTLP Profiles development version: 1.\n",
			want: "1",
		},
		{
			name: "multi digit",
			src:  "// Current OTLP Profiles development version: 12.\n",
			want: "12",
		},
		{
			name:    "missing",
			src:     "syntax = \"proto3\";\n",
			wantErr: true,
		},
		{
			name:    "zero",
			src:     "// Current OTLP Profiles development version: 0.\n",
			wantErr: true,
		},
		{
			name:    "leading zero",
			src:     "// Current OTLP Profiles development version: 01.\n",
			wantErr: true,
		},
		{
			name:    "duplicate",
			src:     "// Current OTLP Profiles development version: 1.\n// Current OTLP Profiles development version: 2.\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseVersion([]byte(tt.src))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseVersion() = %q, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseVersion() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("parseVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "profiles.proto")
	if err := os.WriteFile(protoPath, []byte("// Current OTLP Profiles development version: 2.\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out1 := filepath.Join(dir, "otlp", "development_version.go")
	out2 := filepath.Join(dir, "slim", "development_version.go")
	if err := run(protoPath, []string{out1, out2}); err != nil {
		t.Fatalf("run() unexpected error: %v", err)
	}

	got1, err := os.ReadFile(out1)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := os.ReadFile(out2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got1, got2) {
		t.Errorf("generated outputs differ:\n%s\n---\n%s", got1, got2)
	}
	if !strings.Contains(string(got1), `const DevelopmentVersion = "2"`) {
		t.Errorf("generated output missing expected constant:\n%s", got1)
	}
}
