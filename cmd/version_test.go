package cmd

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormatBuildVersion(t *testing.T) {
	cases := []struct {
		name string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{
			name: "missing build info",
			info: nil,
			ok:   false,
			want: "dev",
		},
		{
			name: "tagged module version",
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.0.12"}},
			ok:   true,
			want: "v0.0.12",
		},
		{
			name: "devel falls back to short vcs revision",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "6ddc6f0abcdef1234567890"},
					{Key: "vcs.modified", Value: "false"},
				},
			},
			ok:   true,
			want: "6ddc6f0",
		},
		{
			name: "devel with dirty working tree",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "6ddc6f0abcdef1234567890"},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			ok:   true,
			want: "6ddc6f0-dirty",
		},
		{
			name: "devel without vcs revision",
			info: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			ok:   true,
			want: "dev",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, formatBuildVersion(tc.info, tc.ok))
		})
	}
}
