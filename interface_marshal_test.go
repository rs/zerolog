//go:build !binary_log
// +build !binary_log

package zerolog

import (
	"bytes"
	"strings"
	"testing"
)

// credentials hides SecretValue when logged through LogObjectMarshaler.
// Issue #600: that method is skipped when the value is a field of another struct.
type credentials struct {
	Name        string
	SecretValue string
}

func (c credentials) MarshalZerologObject(e *Event) {
	e.Str("Name", c.Name).Str("Value", "***masked***")
}

type userWithPassword struct {
	LoginName string
	Password  credentials
}

type userWithPasswordPtr struct {
	LoginName string
	Password  *credentials
}

type taggedUser struct {
	LoginName string      `json:"login"`
	Password  credentials `json:"password"`
}

type users struct {
	List []userWithPassword `json:"list"`
}

func TestInterface_HonorsNestedLogObjectMarshaler(t *testing.T) {
	creds := credentials{Name: "login", SecretValue: "ToPsEcReT"}
	tests := []struct {
		name  string
		value interface{}
		want  string
	}{
		{
			name:  "named field",
			value: userWithPassword{LoginName: "TestUser", Password: creds},
			want:  `{"level":"info","user":{"LoginName":"TestUser","Password":{"Name":"login","Value":"***masked***"}},"message":"nested"}`,
		},
		{
			name:  "pointer field",
			value: userWithPasswordPtr{LoginName: "TestUser", Password: &creds},
			want:  `{"level":"info","user":{"LoginName":"TestUser","Password":{"Name":"login","Value":"***masked***"}},"message":"nested"}`,
		},
		{
			name:  "json name",
			value: taggedUser{LoginName: "TestUser", Password: creds},
			want:  `{"level":"info","user":{"login":"TestUser","password":{"Name":"login","Value":"***masked***"}},"message":"nested"}`,
		},
		{
			name:  "nil pointer field",
			value: userWithPasswordPtr{LoginName: "TestUser"},
			want:  `{"level":"info","user":{"LoginName":"TestUser","Password":null},"message":"nested"}`,
		},
		{
			name:  "sibling html",
			value: userWithPassword{LoginName: "a<b", Password: creds},
			want:  `{"level":"info","user":{"LoginName":"a<b","Password":{"Name":"login","Value":"***masked***"}},"message":"nested"}`,
		},
		{
			name:  "slice field",
			value: users{List: []userWithPassword{{LoginName: "TestUser", Password: creds}}},
			want:  `{"level":"info","user":{"list":[{"LoginName":"TestUser","Password":{"Name":"login","Value":"***masked***"}}]},"message":"nested"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := New(&buf)
			logger.Info().Interface("user", tt.value).Msg("nested")
			got := strings.TrimSpace(buf.String())
			if got != tt.want {
				t.Fatalf("Interface nested marshaler\ngot:  %s\nwant: %s", got, tt.want)
			}
			if strings.Contains(got, "ToPsEcReT") {
				t.Fatalf("secret leaked: %s", got)
			}
		})
	}
}
