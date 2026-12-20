package server

import (
	"slices"
	"testing"
)

func TestWSOrigins(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"https://mamu.education", "https://www.mamu.education"}, []string{"mamu.education", "www.mamu.education"}},
		{[]string{"*"}, []string{"*"}},
		{nil, []string{"*"}}, // не задано — как CORS: любой
		{[]string{"http://localhost:5173"}, []string{"localhost:5173"}},
	}
	for _, c := range cases {
		if got := wsOrigins(c.in); !slices.Equal(got, c.want) {
			t.Errorf("wsOrigins(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}
