package cases

import (
	"github.com/luoliwoshang/aruntimetest/capsule"
	"github.com/luoliwoshang/aruntimetest/eval"
)

// TestCase 是一条测试用例。
type TestCase struct {
	ID          string                // 用例编号
	Description string                // 中文描述
	Capsule     *capsule.SessionCapsule // 系统状态快照
	Expected    *eval.ExpectedOutput    // 期望输出
}

// Ptr 辅助函数。
func Ptr[T any](v T) *T { return &v }

// 常用 taskId / questionId
const (
	TaskJapanTrip      = "task_japan_trip"
	TaskFlightSearch   = "task_flight_search"
	TaskGame           = "task_game"
	QPace              = "q_pace"
	QDepartureCity     = "q_departure_city"
	QGameType          = "q_game_type"
)
