package model

import "github.com/luoliwoshang/aruntimetest/harness"

// Model 是模型调用接口，换模型 = 换实现。
type Model interface {
	Name() string
	Chat(req *harness.LLMRequest) (*harness.LLMResponse, error)
}
