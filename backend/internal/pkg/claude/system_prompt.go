package claude

import _ "embed"

// claudeCodeSystemPromptBody 是 Claude Code 2.1.332 主系统提示词的完整主体
// （sdk-cli 实测抓包 28,407 B）。已移除开头的 SDK 身份句（由 system[1] 的
// CLI 身份块承担）并把 auto memory 示例路径脱敏为通用形态。
//
// 保留全文而不是只挑"中性段落"，是为了让 mimic 请求的 system 体量与章节结构
// 和官方一致；工具相关段落由客户端 tools 声明约束，未声明的工具模型无法实际调用。
//
//go:embed assets/claude_code_system_prompt.txt
var claudeCodeSystemPromptBody string

// ClaudeCodeSystemPromptBody 返回注入到 system[2] 的主体文本。
func ClaudeCodeSystemPromptBody() string {
	return claudeCodeSystemPromptBody
}
