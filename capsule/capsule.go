package capsule

import "github.com/luoliwoshang/aruntimetest/message"

// SessionCapsule 是给 Fast Interaction Model 的系统状态快照。
type SessionCapsule struct {
	LatestUserText           string              `json:"latestUserText"`
	History                  []message.Message   `json:"history"` // 历史聊天记录，最近的在最后
	ForegroundTask           *ForegroundTask     `json:"foregroundTask"`
	BackgroundTasks          []BackgroundTask    `json:"backgroundTasks"`
}

type ForegroundTask struct {
	TaskID           string            `json:"taskId"`
	UserFacingName   string            `json:"userFacingName"`
	Status           string            `json:"status"` // running, waiting_user, paused, completed
	Goal             string            `json:"goal"`
	KnownSlots       map[string]string `json:"knownSlots"`
	PendingQuestions []PendingQuestion `json:"pendingQuestions"`
}

type BackgroundTask struct {
	TaskID           string            `json:"taskId"`
	UserFacingName   string            `json:"userFacingName"`
	Status           string            `json:"status"`
	Goal             string            `json:"goal"`
	PendingQuestions []PendingQuestion `json:"pendingQuestions"`
}

type PendingQuestion struct {
	QuestionID string `json:"questionId"`
	TaskID     string `json:"taskId"`
	Prompt     string `json:"prompt"`
}

