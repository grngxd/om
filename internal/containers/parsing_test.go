package containers

import (
	"reflect"
	"testing"
)

func TestParseContainers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Container
	}{
		{
			name: "multiple containers",
			input: `ID | NAME | STATUS | IMAGE
1 | arch | Up | archlinux:latest
2 | debian | Exited | debian:latest`,
			want: []Container{
				New("arch", "archlinux:latest"),
				New("debian", "debian:latest"),
			},
		},
		{
			name:  "empty list",
			input: `ID | NAME | STATUS | IMAGE`,
			want:  []Container{},
		},
		{
			name: "malformed line",
			input: `ID | NAME | STATUS | IMAGE
invalid line
1 | arch | Up | archlinux:latest`,
			want: []Container{
				New("arch", "archlinux:latest"),
			},
		},
		{
			name: "empty fields",
			input: `ID | NAME | STATUS | IMAGE
1 |  | Up | archlinux:latest`,
			want: []Container{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseContainers(tt.input)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseStatuses(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{
			name: "multiple statuses",
			input: `arch|running
debian|exited
fedora|paused`,
			want: map[string]string{
				"arch":   "running",
				"debian": "exited",
				"fedora": "paused",
			},
		},
		{
			name:  "container name with leading slash",
			input: `/arch|running`,
			want: map[string]string{
				"arch": "running",
			},
		},
		{
			name:  "empty output",
			input: "",
			want:  map[string]string{},
		},
		{
			name: "malformed lines",
			input: `arch|running
invalid
debian|exited`,
			want: map[string]string{
				"arch":   "running",
				"debian": "exited",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseStatuses(tt.input)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
