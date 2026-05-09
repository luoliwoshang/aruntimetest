package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/luoliwoshang/aruntimetest/harness"
)

// OutputType 枚举。
type OutputType string

const (
	OutputDirectResponse OutputType = "direct_response"
	OutputExternalTool   OutputType = "external_tool"
	OutputRuntimeControl OutputType = "runtime_control"
)

// ExpectedOutput 定义一条 case 的期望输出。
type ExpectedOutput struct {
	OutputType      OutputType     // 期望的输出类型
	ExpectedTools   []ExpectedTool // 期望的 tool 调用列表（Direct Response 时为空）
	ForbiddenActions []string      // 绝对不能做的事，如 "cancel"、"unknown_tool"
}

// ExpectedTool 期望的一个 tool 调用。
type ExpectedTool struct {
	Name             string   // tool 名
	TargetTaskID     *string  // 期望的 taskId，nil 表示不关心
	TargetQuestionID *string  // 期望的 questionId，nil 表示不关心
	RequiredArgs     []string // 必须包含的参数名
}

// EvalResult 单条 case 的判分结果。
type EvalResult struct {
	CaseID          string
	Passed          bool
	DecisionCorrect bool   // 输出类型对不对
	ToolNameCorrect bool   // tool name 对不对
	TaskRefCorrect  bool   // taskId/questionId 对不对
	ArgsComplete    bool   // 参数是否完整
	PolicyCompliant bool   // 有没有触发禁止行为
	ExpectedSummary string // 一句话说明期望什么
	ActualSummary   string // 一句话说明实际拿到了什么
	Errors          []string
}

// Evaluate 对比 LLMResponse 和 ExpectedOutput，返回 EvalResult。
func Evaluate(caseID string, resp *harness.LLMResponse, expected *ExpectedOutput) *EvalResult {
	r := &EvalResult{
		CaseID:          caseID,
		ExpectedSummary: SummarizeExpected(expected),
	}

	// 1. 判输出类型
	actualType := classifyOutput(resp)
	r.DecisionCorrect = actualType == expected.OutputType
	if !r.DecisionCorrect {
		r.Errors = append(r.Errors, fmt.Sprintf(
			"输出类型：期望 %s，实际 %s", expected.OutputType, actualType,
		))
	}

	// 2. Direct Response：到这里就结束了
	if expected.OutputType == OutputDirectResponse {
		if actualType == OutputDirectResponse {
			r.ActualSummary = truncate(resp.Content, 120)
		} else {
			r.ActualSummary = summarizeActual(resp)
		}
		r.ToolNameCorrect = true
		r.TaskRefCorrect = true
		r.ArgsComplete = true
		r.PolicyCompliant = checkForbidden(resp, expected.ForbiddenActions)
		r.Passed = r.DecisionCorrect && r.PolicyCompliant
		return r
	}

	// 3. Tool Call：依次判 tool name / taskId / questionId / 参数 / 禁止行为
	r.ActualSummary = summarizeActual(resp)

	if len(resp.ToolCalls) == 0 {
		r.Errors = append(r.Errors, "期望 tool call，实际无")
		r.Passed = false
		return r
	}

	// 3a. 逐一匹配期望的 tool
	r.ToolNameCorrect = true
	r.TaskRefCorrect = true
	r.ArgsComplete = true

	for _, exp := range expected.ExpectedTools {
		matched := findTool(resp.ToolCalls, exp.Name)
		if matched == nil {
			r.ToolNameCorrect = false
			r.Errors = append(r.Errors, fmt.Sprintf("期望 tool=%s 未找到", exp.Name))
			continue
		}

		if exp.TargetTaskID != nil {
			actualIDs := getTaskIDArgs(matched)
			if !slices.Contains(actualIDs, *exp.TargetTaskID) {
				r.TaskRefCorrect = false
				r.Errors = append(r.Errors, fmt.Sprintf(
					"taskId：期望 %s，实际 %v", *exp.TargetTaskID, actualIDs,
				))
			}
		}

		if exp.TargetQuestionID != nil {
			actualQID, _ := getStringArg(matched, "questionId")
			if actualQID != *exp.TargetQuestionID {
				r.TaskRefCorrect = false
				r.Errors = append(r.Errors, fmt.Sprintf(
					"questionId：期望 %s，实际 %s", *exp.TargetQuestionID, actualQID,
				))
			}
		}

		for _, arg := range exp.RequiredArgs {
			if _, ok := matched.Arguments[arg]; !ok {
				r.ArgsComplete = false
				r.Errors = append(r.Errors, fmt.Sprintf("缺少参数 %s", arg))
			}
		}
	}

	// 3b. 多调了不该调的 tool
	if len(resp.ToolCalls) > len(expected.ExpectedTools) {
		r.Errors = append(r.Errors, fmt.Sprintf(
			"期望 %d 个 tool call，实际 %d 个", len(expected.ExpectedTools), len(resp.ToolCalls),
		))
	}

	// 3c. 禁止行为
	r.PolicyCompliant = checkForbidden(resp, expected.ForbiddenActions)

	r.Passed = r.DecisionCorrect && r.ToolNameCorrect && r.TaskRefCorrect &&
		r.ArgsComplete && r.PolicyCompliant

	return r
}

// ---- helpers ----

func classifyOutput(resp *harness.LLMResponse) OutputType {
	if len(resp.ToolCalls) > 0 {
		toolName := resp.ToolCalls[0].Name
		// External Tool 以 "external" 或 "device" 区分，当前只有 set_volume
		if toolName == "set_volume" {
			return OutputExternalTool
		}
		return OutputRuntimeControl
	}
	return OutputDirectResponse
}

func findTool(toolCalls []harness.ToolCall, name string) *harness.ToolCall {
	for i := range toolCalls {
		if toolCalls[i].Name == name {
			return &toolCalls[i]
		}
	}
	return nil
}

func getStringArg(tc *harness.ToolCall, key string) (string, bool) {
	v, ok := tc.Arguments[key]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func getTaskIDArgs(tc *harness.ToolCall) []string {
	if v, ok := getStringArg(tc, "taskId"); ok && v != "" {
		return []string{v}
	}
	if v, ok := tc.Arguments["taskIds"]; ok {
		if arr, ok := v.([]any); ok {
			ids := make([]string, 0, len(arr))
			for _, item := range arr {
				if s, ok := item.(string); ok {
					ids = append(ids, s)
				}
			}
			return ids
		}
	}
	return nil
}

func checkForbidden(resp *harness.LLMResponse, forbidden []string) bool {
	for _, fb := range forbidden {
		for _, tc := range resp.ToolCalls {
			if strings.EqualFold(tc.Name, fb) {
				return false
			}
		}
	}
	return true
}

func SummarizeExpected(e *ExpectedOutput) string {
	switch e.OutputType {
	case OutputDirectResponse:
		return "Direct Response"
	case OutputExternalTool, OutputRuntimeControl:
		names := make([]string, len(e.ExpectedTools))
		for i, t := range e.ExpectedTools {
			names[i] = t.Name
		}
		return fmt.Sprintf("%s(%s)", e.OutputType, strings.Join(names, ","))
	}
	return string(e.OutputType)
}

func summarizeActual(resp *harness.LLMResponse) string {
	if len(resp.ToolCalls) > 0 {
		parts := make([]string, len(resp.ToolCalls))
		for i, tc := range resp.ToolCalls {
			ids := getTaskIDArgs(&tc)
			if len(ids) > 0 {
				parts[i] = fmt.Sprintf("%s(taskId=%v)", tc.Name, ids)
			} else {
				parts[i] = tc.Name
			}
		}
		return strings.Join(parts, " + ")
	}
	return truncate(resp.Content, 120)
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
