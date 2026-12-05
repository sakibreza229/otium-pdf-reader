// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestDetectTerminal(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want termEnv
	}{
		{
			name: "kitty via KITTY_WINDOW_ID",
			env:  map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-256color"},
			want: envKitty,
		},
		{
			name: "kitty via TERM",
			env:  map[string]string{"TERM": "xterm-kitty"},
			want: envKitty,
		},
		{
			name: "other terminal",
			env:  map[string]string{"TERM": "xterm-256color"},
			want: envOther,
		},
		{
			name: "tmux inside kitty",
			env:  map[string]string{"KITTY_WINDOW_ID": "1", "TERM": "xterm-kitty", "TMUX": "/tmp/tmux-1000/default,1,0"},
			want: envMultiplexer,
		},
		{
			name: "screen inside kitty",
			env:  map[string]string{"KITTY_WINDOW_ID": "1", "STY": "1234.pts-0"},
			want: envMultiplexer,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := detectTerminal(func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
