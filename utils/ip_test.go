package utils

import "testing"

func TestNormalizeIP(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "whitespace", in: "   ", want: ""},
		{name: "ipv6 loopback short", in: "::1", want: "127.0.0.1"},
		{name: "ipv6 loopback expanded", in: "0:0:0:0:0:0:0:1", want: "127.0.0.1"},
		{name: "ipv6 loopback bracketed", in: "[::1]", want: "127.0.0.1"},
		{name: "ipv6 loopback with port", in: "[::1]:54321", want: "127.0.0.1"},
		{name: "ipv4 mapped ipv6", in: "::ffff:192.168.1.5", want: "192.168.1.5"},
		{name: "ipv4 mapped ipv6 uppercase", in: "::FFFF:10.24.8.15", want: "10.24.8.15"},
		{name: "ipv4 mapped ipv6 bracketed with port", in: "[::ffff:10.24.8.15]:443", want: "10.24.8.15"},
		{name: "ipv4 mapped loopback", in: "::ffff:127.0.0.1", want: "127.0.0.1"},
		{name: "plain ipv4", in: "10.24.8.15", want: "10.24.8.15"},
		{name: "ipv4 with spaces and port", in: " 10.24.8.15:8080 ", want: "10.24.8.15"},
		{name: "ipv4 non-default loopback preserved", in: "127.0.0.2", want: "127.0.0.2"},
		{name: "global ipv6 canonicalized", in: "2001:0db8:0000:0000::1", want: "2001:db8::1"},
		{name: "global ipv6 with port", in: "[2001:db8::1]:8443", want: "2001:db8::1"},
		{name: "invalid string preserved", in: "unknown-host", want: "unknown-host"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeIP(tc.in); got != tc.want {
				t.Errorf("NormalizeIP(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
