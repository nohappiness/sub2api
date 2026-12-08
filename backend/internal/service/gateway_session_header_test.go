//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnthropicSessionIDFromBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "json format",
			body: `{"metadata":{"user_id":"{\"device_id\":\"272675916c4b6a9792606881743914b2a7b59300d24d48f8b3fd9161c8222938\",\"account_uuid\":\"\",\"session_id\":\"c686f3bc-0f82-431d-afac-8275aa38e51f\"}"}}`,
			want: "c686f3bc-0f82-431d-afac-8275aa38e51f",
		},
		{
			name: "legacy format",
			body: `{"metadata":{"user_id":"user_272675916c4b6a9792606881743914b2a7b59300d24d48f8b3fd9161c8222938_account__session_c686f3bc-0f82-431d-afac-8275aa38e51f"}}`,
			want: "c686f3bc-0f82-431d-afac-8275aa38e51f",
		},
		{
			name: "missing metadata",
			body: `{}`,
			want: "",
		},
		{
			name: "unparseable user id",
			body: `{"metadata":{"user_id":"not-a-user-id"}}`,
			want: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, anthropicSessionIDFromBody([]byte(tc.body)))
		})
	}
}
