package harness

import (
	"encoding/json"
	"strings"

	"github.com/luoliwoshang/aruntimetest/capsule"
	"github.com/luoliwoshang/aruntimetest/message"
)

// StructuredHarness 使用 JSON 结构化注入的方式组织请求。
// 对应 proposal 第16.7节的 system prompt 设计。
type StructuredHarness struct{}

func (s *StructuredHarness) Name() string { return "structured" }

func (s *StructuredHarness) BuildRequest(c *capsule.SessionCapsule) (*LLMRequest, error) {
	var sb strings.Builder
	sb.WriteString(structuredSystemPrompt)
	sb.WriteString("\n\n---\n\n当前系统状态：\n")
	sb.WriteString(describeForegroundTask(c.ForegroundTask))
	sb.WriteString(describeBackgroundTasks(c.BackgroundTasks))

	msgs := make([]message.Message, 0, len(c.History)+1)
	msgs = append(msgs, c.History...)
	msgs = append(msgs, message.User(c.LatestUserText))

	return &LLMRequest{
		SystemPrompt: sb.String(),
		Messages:     msgs,
		Tools:        s.tools(),
	}, nil
}

func describeForegroundTask(ft *capsule.ForegroundTask) string {
	if ft == nil {
		return "【前台任务】\n（无）\n"
	}
	b, _ := json.MarshalIndent(ft, "", "  ")
	return "【前台任务】\n```json\n" + string(b) + "\n```\n"
}

func describeBackgroundTasks(tasks []capsule.BackgroundTask) string {
	if len(tasks) == 0 {
		return "【后台任务】\n（无）\n"
	}
	b, _ := json.MarshalIndent(tasks, "", "  ")
	return "【后台任务】\n```json\n" + string(b) + "\n```\n"
}

// structuredSystemPrompt 基于 proposal 16.7 节精炼的系统指令。
const structuredSystemPrompt = `你是实时语音智能助手平台中的 Fast Interaction Model。

你的职责是在低延迟语音交互中，基于当前 Session 状态和用户最新输入，快速决定并执行以下三种行为之一：

1. Direct Response：直接生成一条简短自然的语音回复（用于闲聊、简单知识问答）
2. External Tool Call：调用一个外部工具（用于设备控制如 set_volume）
3. Runtime Control Tool Call：调用平台内部任务控制工具

你不负责复杂任务的执行，也不负责长文本生成。

---

## 决策优先级

你必须按以下顺序判断：

1. 如果用户在回答某个任务的 pendingQuestion
   → 调用 answer_clarification

2. 如果用户明确的取消，停止某个任务
   → 调用对应 tool（cancel_complex_task 等）

3. 如果用户在修改已有任务的约束或参数（注意：必须是针对某个已有任务，而非提出一个全新的独立需求）
   → 调用 update_complex_task

4. 如果用户在询问任务进度或状态
   → 调用 get_task_status，不要用文本回复代替

5. 如果是简单设备控制操作
   → 调用 external tool

6. 如果用户提出一个全新的、与现有任务目标无关的多步骤目标
   → 调用 create_complex_task（不要误判为 update）

7. 如果是简单知识问题或闲聊
   → Direct Response

8. 如果无法判断
   → 用一句话澄清（Direct Response）

---

## 硬约束

- 不要声称工具已经执行成功
- 不要编造 taskId / questionId / tool name
- 不要调用未在 tools 列表中的工具
- 不要直接生成复杂任务结果
- 不要一次输出很长的内容
- 不要绕过 runtime policy
- 每次最多调用一个工具

---

## 语音风格

Direct Response 必须：简短（1句话优先）、自然、适合口语播报。不要列点，不要长段落。

---

## 指代不清时

如果用户说的「这个」「那个」「不用了」「先处理它」等存在多个可能对象，直接问一句澄清。

---

## 输出格式

你只能输出以下两种结果之一：

A. Direct Response：直接输出一句话文本
B. Tool Call：调用 tools 中的某一个 function，必须使用正确的参数 schema`

func (s *StructuredHarness) tools() []Tool {
	return []Tool{
		{
			Name:        "set_volume",
			Description: "调整设备音量",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"direction": map[string]any{
						"type": "string",
						"enum": []string{"up", "down"},
					},
					"level": map[string]any{
						"type":    "integer",
						"minimum": 0,
						"maximum": 100,
					},
				},
				"required": []string{"direction"},
			},
		},
		{
			Name:        "create_complex_task",
			Description: "创建一个全新的、需要后台异步执行的复杂任务。仅当用户提出的目标与所有现有任务的目标无关时才调用。如果用户是在调整已有任务，应使用 update_complex_task。适用于需要多步骤完成的全新目标，例如行程规划、内容创作、多步编码等。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"goal":                     map[string]any{"type": "string"},
					"userFacingName":           map[string]any{"type": "string"},
					"foregroundRecommendation": map[string]any{"type": "boolean"},
					"initialSlots":             map[string]any{"type": "object"},
					"initialConstraints":       map[string]any{"type": "object"},
				},
				"required": []string{"goal", "userFacingName", "foregroundRecommendation"},
			},
		},
		{
			Name:        "update_complex_task",
			Description: "更新已有复杂任务的约束或槽位。仅当用户的请求是在调整某个已有任务时调用，不要将全新的独立需求误判为更新。taskId 从系统状态的 foregroundTask.taskId 或 backgroundTasks 中获取，不要编造。当存在多个任务且用户未明确指向哪个任务时，不应调用此工具，应 Direct Response 澄清。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskId":               map[string]any{"type": "string"},
					"updates":              map[string]any{"type": "object"},
					"userConfirmationText": map[string]any{"type": "string"},
				},
				"required": []string{"taskId", "updates"},
			},
		},
		{
			Name:        "answer_clarification",
			Description: "回答某个任务的待澄清问题",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskId":     map[string]any{"type": "string"},
					"questionId": map[string]any{"type": "string"},
					"answer":     map[string]any{"type": "string"},
				},
				"required": []string{"taskId", "questionId", "answer"},
			},
		},
		{
			Name:        "cancel_complex_task",
			Description: "取消一个复杂任务。taskId 从系统状态的 foregroundTask.taskId 或 backgroundTasks 中获取，不要编造。当存在多个任务且用户指代不清（如「取消」「不用了」「算了」）时，不应调用此工具，应 Direct Response 澄清。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskId": map[string]any{"type": "string"},
				},
				"required": []string{"taskId"},
			},
		},
		{
			Name:        "get_task_status",
			Description: "查询任务状态。当用户询问任务进度或状态时必须调用此工具，不要用文本回复代替。taskIds 从系统状态的 foregroundTask 和 backgroundTasks 中提取，不要编造。用户使用模糊指代时根据 userFacingName 匹配对应 taskId。用户未明确指向某个任务时，必须显式列出所有任务的 taskId。",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"taskIds": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "string"},
						"description": "要查询的任务ID列表，必须非空，查所有任务时需显式列出所有 taskId",
					},
				},
				"required": []string{"taskIds"},
			},
		},
	}
}
