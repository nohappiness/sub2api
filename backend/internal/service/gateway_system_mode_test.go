//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestRewriteSystemMode_AppendKeepsClientPromptInSystem(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-6","system":"You are a helpful assistant.","messages":[{"role":"user","content":"hi"}]}`)

	out := rewriteSystemForNonClaudeCodeWithPromptBlocks(
		body, "You are a helpful assistant.", "", "", ClaudeOAuthSystemModeAppend,
	)

	system := gjson.GetBytes(out, "system")
	require.True(t, system.IsArray())
	require.Len(t, system.Array(), 4, "append 模式应在 CLI 三块之后追加客户端 system")
	require.Equal(t, "You are a helpful assistant.", system.Array()[3].Get("text").String())
	require.Len(t, gjson.GetBytes(out, "messages").Array(), 1, "append 模式不应改动 messages")
}

func TestRewriteSystemMode_AppendStripsDuplicateCLIIdentity(t *testing.T) {
	clientSystem := "You are Claude Code, Anthropic's official CLI for Claude.\n\nExtra project rules."
	body := []byte(`{"model":"claude-sonnet-4-6","system":"placeholder","messages":[{"role":"user","content":"hi"}]}`)

	out := rewriteSystemForNonClaudeCodeWithPromptBlocks(
		body, clientSystem, "", "", ClaudeOAuthSystemModeAppend,
	)

	system := gjson.GetBytes(out, "system").Array()
	require.Len(t, system, 4)
	require.Equal(t, "Extra project rules.", system[3].Get("text").String(),
		"重复的 Claude Code 身份句应被剥掉，只保留追加内容")
}

func TestRewriteSystemMode_AppendSkipsEmptyClientSystem(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-6","messages":[{"role":"user","content":"hi"}]}`)

	out := rewriteSystemForNonClaudeCodeWithPromptBlocks(body, nil, "", "", ClaudeOAuthSystemModeAppend)

	require.Len(t, gjson.GetBytes(out, "system").Array(), 3)
	require.Len(t, gjson.GetBytes(out, "messages").Array(), 1)
}

func TestRewriteSystemMode_MigrateKeepsLegacyShape(t *testing.T) {
	body := []byte(`{"model":"claude-sonnet-4-6","system":"You are a helpful assistant.","messages":[{"role":"user","content":"hi"}]}`)

	out := rewriteSystemForNonClaudeCodeWithPromptBlocks(
		body, "You are a helpful assistant.", "", "", ClaudeOAuthSystemModeMigrate,
	)

	require.Len(t, gjson.GetBytes(out, "system").Array(), 3, "migrate 模式 system 仍是 CLI 三块")
	messages := gjson.GetBytes(out, "messages").Array()
	require.Len(t, messages, 3, "migrate 模式应插入 instruction + ack 两条")
	require.Contains(t, messages[0].Get("content.0.text").String(), "[System Instructions]")
	require.Equal(t, "user", messages[0].Get("role").String())
	require.Equal(t, "assistant", messages[1].Get("role").String())
}
