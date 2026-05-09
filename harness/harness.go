package harness

import (
	"github.com/luoliwoshang/aruntimetest/message"

	"github.com/luoliwoshang/aruntimetest/capsule"
)

// LLMRequest 是发送给模型的请求。
type LLMRequest struct {
	SystemPrompt string
	Messages     []message.Message
	Tools        []Tool
}

// Tool 描述一个可用工具（对应 OpenAI function calling schema）。
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// LLMResponse 是模型返回的原始结果，不感知具体 harness。
type LLMResponse struct {
	Content   string     // Direct Response 文本
	ToolCalls []ToolCall // Tool Call 列表
}

type ToolCall struct {
	Name      string
	Arguments map[string]any
}

// Harness 负责将 SessionCapsule 组装成 LLMRequest。
// 换组织方式 = 换 Harness 实现，capsule 数据和 evaluator 不受影响。
type Harness interface {
	Name() string
	BuildRequest(c *capsule.SessionCapsule) (*LLMRequest, error)
}
