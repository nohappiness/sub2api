//go:build unit

package service

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/stretchr/testify/require"
)

// TestFullClaudeCodeMimicryBetas_MatchesCLI2332Capture 固定 2.1.332 抓包得到的
// 默认 beta 集合与顺序。任何增删都应先对照官方 CLI 实测流量再改。
func TestFullClaudeCodeMimicryBetas_MatchesCLI2332Capture(t *testing.T) {
	want := []string{
		"claude-code-20250219",
		"oauth-2025-04-20",
		"interleaved-thinking-2025-05-14",
		"context-management-2025-06-27",
		"thinking-token-count-2026-05-13",
		"advanced-tool-use-2025-11-20",
	}
	require.Equal(t, want, claude.FullClaudeCodeMimicryBetas())
}

func TestInferClaudeCodeCompatibilityBetas(t *testing.T) {
	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "empty body",
			body: `{}`,
			want: nil,
		},
		{
			name: "thinking block binding",
			body: `{"thinking":{"type":"enabled","block_binding":true}}`,
			want: []string{claude.BetaThinkingBindingControls},
		},
		{
			name: "message level output_config",
			body: `{"messages":[{"role":"assistant","output_config":{"effort":"high"}}]}`,
			want: []string{claude.BetaMidConversationOutputConfig},
		},
		{
			name: "top level effort",
			body: `{"effort":"high"}`,
			want: []string{claude.BetaEffort},
		},
		{
			name: "output_config effort",
			body: `{"output_config":{"effort":"high"}}`,
			want: []string{claude.BetaEffort},
		},
		{
			name: "cache ttl 1h compact",
			body: `{"system":[{"type":"text","text":"x","cache_control":{"type":"ephemeral","ttl":"1h"}}]}`,
			want: []string{claude.BetaExtendedCacheTTL},
		},
		{
			name: "cache ttl 1h spaced",
			body: `{"system":[{"type":"text","text":"x","cache_control":{"type": "ephemeral", "ttl": "1h"}}]}`,
			want: []string{claude.BetaExtendedCacheTTL},
		},
		{
			name: "no inference for default cache ttl",
			body: `{"system":[{"type":"text","text":"x","cache_control":{"type":"ephemeral","ttl":"5m"}}]}`,
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, inferClaudeCodeCompatibilityBetas([]byte(tc.body)))
		})
	}
}
