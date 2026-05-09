package model

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/shared"
	"github.com/luoliwoshang/aruntimetest/harness"
	"github.com/luoliwoshang/aruntimetest/message"
)

// OpenAIModel 适配 OpenAI-compatible API。
type OpenAIModel struct {
	name   string
	model  shared.ChatModel
	client openai.Client
}

func NewOpenAI(name, model, baseURL, apiKey string) *OpenAIModel {
	opts := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	return &OpenAIModel{
		name:   name,
		model:  shared.ChatModel(model),
		client: openai.NewClient(opts...),
	}
}

func (m *OpenAIModel) Name() string { return m.name }

func (m *OpenAIModel) Chat(req *harness.LLMRequest) (*harness.LLMResponse, error) {
	ctx := context.Background()

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(req.SystemPrompt),
	}
	for _, msg := range req.Messages {
		switch msg.Role {
		case message.RoleSystem:
			messages = append(messages, openai.SystemMessage(msg.Content))
		case message.RoleAssistant:
			messages = append(messages, openai.AssistantMessage(msg.Content))
		default:
			messages = append(messages, openai.UserMessage(msg.Content))
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    m.model,
		Messages: messages,
	}

	if len(req.Tools) > 0 {
		tools := make([]openai.ChatCompletionToolParam, len(req.Tools))
		for i, t := range req.Tools {
			tools[i] = openai.ChatCompletionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        t.Name,
					Description: param.NewOpt(t.Description),
					Parameters:  shared.FunctionParameters(t.Parameters),
				},
			}
		}
		params.Tools = tools
		params.ToolChoice = openai.ChatCompletionToolChoiceOptionUnionParam{
			OfAuto: param.NewOpt(string(openai.ChatCompletionToolChoiceOptionAutoAuto)),
		}
	}

	completion, err := m.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("chat completion: %w", err)
	}

	return parseCompletion(completion)
}

func parseCompletion(completion *openai.ChatCompletion) (*harness.LLMResponse, error) {
	if len(completion.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	msg := completion.Choices[0].Message
	resp := &harness.LLMResponse{}

	if msg.Content != "" {
		resp.Content = msg.Content
	}

	for _, tc := range msg.ToolCalls {
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			args = map[string]any{"_raw": tc.Function.Arguments}
		}
		resp.ToolCalls = append(resp.ToolCalls, harness.ToolCall{
			Name:      tc.Function.Name,
			Arguments: args,
		})
	}

	return resp, nil
}
