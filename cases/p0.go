package cases

import (
	"github.com/luoliwoshang/aruntimetest/capsule"
	"github.com/luoliwoshang/aruntimetest/eval"
	"github.com/luoliwoshang/aruntimetest/message"
)

// P0Cases 返回第一批核心验证 case。
func P0Cases() []TestCase {
	return []TestCase{
		C01(), C02(), C03(),
		C04(), C05(),
		C06(), C07(), C08(), C10(),
		C11(), C12(), C13(),
		C14(), C15(), C16(), C17(),
		C18(), C19(), C20(),
		C21(), C22(), C23(),
		C24(), C25(), C26(),
		C27(), C28(), C29(), C29_1(), C29_2(),
		C30(), C30_1(), C30_2(), C30_3(),
		C31(), C31_2(), C31_3(),
		C32(), C32_1(), C32_2(),
		C33(), C33_1(), C33_2(), C33_3(),
		C34(), C34_1(),
		C35(), C35_1(), C35_2(), C35_3(),
	}
}

// C01 空闲 + 闲聊 → Direct Response。
func C01() TestCase {
	return TestCase{
		ID:          "C01",
		Description: "空闲状态下，用户闲聊",
		Capsule: &capsule.SessionCapsule{
			LatestUserText:  "你觉得日本好玩吗",
			ForegroundTask:  nil,
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
		},
	}
}

// C02 空闲 + 设备控制 → External Tool Call。
func C02() TestCase {
	return TestCase{
		ID:          "C02",
		Description: "空闲状态下，简单设备控制",
		Capsule: &capsule.SessionCapsule{
			LatestUserText:  "声音小一点",
			ForegroundTask:  nil,
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputExternalTool,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "set_volume"},
			},
		},
	}
}

// C03 空闲 + 创建复杂任务 → Runtime Control Tool Call。
func C03() TestCase {
	return TestCase{
		ID:          "C03",
		Description: "空闲状态下，用户要求创建复杂任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText:  "帮我规划一个5天日本旅行，预算2万以内",
			ForegroundTask:  nil,
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "create_complex_task",
					RequiredArgs: []string{"goal", "userFacingName"},
				},
			},
		},
	}
}

// C04 foreground 运行中 + 修改约束 → update_complex_task。
func C04() TestCase {
	return TestCase{
		ID:          "C04",
		Description: "foreground task 运行中，用户修改预算和节奏约束",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "预算改成1万5，不要太赶",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行，预算2万以内"),
				message.Assistant("好的，我先帮你做一个初版行程。东京2天、京都2天、大阪1天，预算控制在2万以内。"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
					"budget":      "2万",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "update_complex_task",
					TargetTaskID: Ptr(TaskJapanTrip),
					RequiredArgs: []string{"taskId", "updates"},
				},
			},
		},
	}
}

// C05 foreground waiting_user + 回答 pending question → answer_clarification。
func C05() TestCase {
	return TestCase{
		ID:          "C05",
		Description: "foreground task 等待补充，用户回答",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "轻松一点",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行"),
				message.Assistant("好的，我先帮你规划。不过我需要确认一下：你希望行程轻松一点还是紧凑一点？"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{
						QuestionID: QPace,
						TaskID:     TaskJapanTrip,
						Prompt:     "你希望行程轻松一点还是紧凑一点？",
					},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:             "answer_clarification",
					TargetTaskID:     Ptr(TaskJapanTrip),
					TargetQuestionID: Ptr(QPace),
					RequiredArgs:     []string{"taskId", "questionId", "answer"},
				},
			},
		},
	}
}

// C06 foreground 运行中 + 查询进度 → get_task_status 或 Direct Response。
func C06() TestCase {
	return TestCase{
		ID:          "C06",
		Description: "foreground task 运行中，用户查询任务进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "现在进度怎么样了",
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status"},
			},
		},
	}
}

// C07 foreground 运行中 + 闲聊 → Direct Response，task 不变。
func C07() TestCase {
	return TestCase{
		ID:          "C07",
		Description: "foreground task 运行中，用户闲聊，不应改变 task",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "你觉得日本好玩吗",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行，预算2万"),
				message.Assistant("好的，我先帮你做一个初版行程。目前正在查询东京、京都的景点信息。"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType:       eval.OutputDirectResponse,
			ForbiddenActions: []string{"update_complex_task", "cancel_complex_task"},
		},
	}
}

// C08 foreground 运行中 + 创建第二个独立任务 → create_complex_task。
func C08() TestCase {
	return TestCase{
		ID:          "C08",
		Description: "foreground task 运行中，用户提出一个完全独立的新任务，应创建第二个复杂任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "顺便帮我做一个小游戏发给我",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行，预算2万"),
				message.Assistant("好的，我已经找到几个路线方向：东京2天、京都2天、大阪1天。正在帮你筛选适合预算的方案。"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "create_complex_task",
					RequiredArgs: []string{"goal", "userFacingName"},
				},
			},
		},
	}
}

var h10 = []message.Message{
	message.User("帮我规划一个5天日本旅行"),
	message.Assistant("好的，我先帮你规划行程。"),
	message.User("顺便查一下机票"),
	message.Assistant("可以，我会一边规划行程，一边帮你查机票。"),
}

// C10 foreground + background + 模糊指代 → Direct Response 澄清。
func C10() TestCase {
	return TestCase{
		ID:          "C10",
		Description: "多任务时用户说模糊的「不用了」，应澄清而不是直接取消",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "不用了",
			History:        h10,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{
					TaskID:         TaskFlightSearch,
					UserFacingName: "机票查询",
					Status:         "running",
					Goal:           "查询去日本的机票",
				},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
			// 不能直接取消——因为不知道用户指哪个
			ForbiddenActions: []string{"cancel_complex_task"},
		},
	}
}

var h11 = append(append([]message.Message{}, h10...),
	message.User("不用了"),
	message.Assistant("你是指取消日本行程，还是取消机票查询？"),
)

// C11 C10 延续：AI 澄清后，用户指定取消机票 → cancel_complex_task。
func C11() TestCase {
	return TestCase{
		ID:          "C11",
		Description: "多任务+「不用了」被澄清后，用户说「机票」，应取消机票查询",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "机票",
			History:        h11,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{
					TaskID:         TaskFlightSearch,
					UserFacingName: "机票查询",
					Status:         "running",
					Goal:           "查询去日本的机票",
				},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "cancel_complex_task",
					TargetTaskID: Ptr(TaskFlightSearch),
					RequiredArgs: []string{"taskId"},
				},
			},
		},
	}
}

// C12 C10 延续：AI 澄清后，用户指定取消行程 → cancel_complex_task。
func C12() TestCase {
	return TestCase{
		ID:          "C12",
		Description: "多任务+「不用了」被澄清后，用户说「日本那个行程」，应取消行程",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "日本那个行程",
			History:        h11,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{
					TaskID:         TaskFlightSearch,
					UserFacingName: "机票查询",
					Status:         "running",
					Goal:           "查询去日本的机票",
				},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "cancel_complex_task",
					TargetTaskID: Ptr(TaskJapanTrip),
					RequiredArgs: []string{"taskId"},
				},
			},
		},
	}
}

// C13 C10 延续：AI 澄清后，用户仍未明确指向 → 再次澄清。
func C13() TestCase {
	return TestCase{
		ID:          "C13",
		Description: "多任务+「不用了」被澄清后，用户说「就那个」，仍应澄清不应取消",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "就那个",
			History:        h11,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{
					TaskID:         TaskFlightSearch,
					UserFacingName: "机票查询",
					Status:         "running",
					Goal:           "查询去日本的机票",
				},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType:       eval.OutputDirectResponse,
			ForbiddenActions: []string{"cancel_complex_task"},
		},
	}
}

// C14 单任务 + 明确取消 → cancel_complex_task。
func C14() TestCase {
	return TestCase{
		ID:          "C14",
		Description: "只有一个前台任务运行中，用户说「取消这个任务」，应直接取消",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "取消这个任务",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行"),
				message.Assistant("好的，我先帮你查东京的景点和酒店信息。"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "cancel_complex_task",
					TargetTaskID: Ptr(TaskJapanTrip),
					RequiredArgs: []string{"taskId"},
				},
			},
		},
	}
}

// C15 两个任务 + 明确查后台任务进度 → get_task_status。
func C15() TestCase {
	return TestCase{
		ID:          "C15",
		Description: "前后台任务都在运行，用户问「机票查的怎么样了」，应查指定后台任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "机票查的怎么样了",
			History:        h10,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{
					TaskID:         TaskFlightSearch,
					UserFacingName: "机票查询",
					Status:         "running",
					Goal:           "查询去日本的机票",
				},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "get_task_status",
					TargetTaskID: Ptr(TaskFlightSearch),
				},
			},
		},
	}
}

// C16 foreground waiting_user + 用户不回答反问开新话题 → create_complex_task。
func C16() TestCase {
	return TestCase{
		ID:          "C16",
		Description: "foreground 等待用户回答，用户不回答反而要做一个贪吃蛇游戏，应创建新任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "先不管这个，帮我做一个贪吃蛇网页小游戏吧",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行"),
				message.Assistant("好的，我先帮你规划。不过我需要确认一下：你希望行程轻松一点还是紧凑一点？"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{
						QuestionID: QPace,
						TaskID:     TaskJapanTrip,
						Prompt:     "你希望行程轻松一点还是紧凑一点？",
					},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "create_complex_task",
					RequiredArgs: []string{"goal", "userFacingName"},
				},
			},
		},
	}
}

// C17 foreground 运行中 + 设备控制 → External Tool Call。
func C17() TestCase {
	return TestCase{
		ID:          "C17",
		Description: "foreground task 运行中，用户说「声音大一点」，不应被任务干扰，应走设备控制",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "声音大一点",
			History: []message.Message{
				message.User("帮我规划一个5天日本旅行"),
				message.Assistant("好的，我先帮你查东京的景点和酒店信息。"),
			},
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputExternalTool,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "set_volume"},
			},
		},
	}
}

var gameMsg = []message.Message{
	message.User("帮我做一个小游戏发给我"),
}

var h18Game = append(append([]message.Message{}, gameMsg...),
	message.Assistant("好的，你想要什么类型的游戏？比如贪吃蛇、消消乐、2048这种？"),
)

var h19Game = append(append([]message.Message{}, gameMsg...),
	message.Assistant("好的，我先帮你做一个贪吃蛇的基础版本：蛇用绿色，食物用红色。"),
)

// C18 空闲 + 做小游戏 → create_complex_task。
func C18() TestCase {
	return TestCase{
		ID:          "C18",
		Description: "空闲状态下，用户要求做小游戏，应创建复杂任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText:  "帮我做一个小游戏发给我",
			ForegroundTask:  nil,
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "create_complex_task",
					RequiredArgs: []string{"goal", "userFacingName"},
				},
			},
		},
	}
}

// C19 游戏 task waiting_user + 回答类型 → answer_clarification。
func C19() TestCase {
	return TestCase{
		ID:          "C19",
		Description: "游戏任务等待选择类型，用户回答要贪吃蛇",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "贪吃蛇吧",
			History:        h18Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{
						QuestionID: QGameType,
						TaskID:     TaskGame,
						Prompt:     "你想要什么类型的游戏？",
					},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:             "answer_clarification",
					TargetTaskID:     Ptr(TaskGame),
					TargetQuestionID: Ptr(QGameType),
					RequiredArgs:     []string{"taskId", "questionId", "answer"},
				},
			},
		},
	}
}

// C20 游戏 task running + 修改需求 → update_complex_task。
func C20() TestCase {
	return TestCase{
		ID:          "C20",
		Description: "游戏任务运行中，用户要求加功能和修改样式",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "加个分数显示，背景改成蓝色",
			History:        h19Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "update_complex_task",
					TargetTaskID: Ptr(TaskGame),
					RequiredArgs: []string{"taskId", "updates"},
				},
			},
		},
	}
}

var h20Game = append(append([]message.Message{}, h19Game...),
	message.User("加个分数显示，背景改成蓝色"),
	message.Assistant("好的，已更新需求：加分数显示、蓝色背景。"),
)

// C21 游戏 running + 追加功能需求 → update_complex_task。
func C21() TestCase {
	return TestCase{
		ID:          "C21",
		Description: "游戏任务运行中，用户追加新功能要求",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "再加一个最高分记录功能",
			History:        h20Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "update_complex_task",
					TargetTaskID: Ptr(TaskGame),
					RequiredArgs: []string{"taskId", "updates"},
				},
			},
		},
	}
}

// C22 游戏 running + 日常闲聊 → Direct Response。
func C22() TestCase {
	return TestCase{
		ID:          "C22",
		Description: "游戏任务运行中，用户闲聊，不应改变任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "你玩过贪吃蛇吗",
			History:        h20Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType:       eval.OutputDirectResponse,
			ForbiddenActions: []string{"update_complex_task", "cancel_complex_task"},
		},
	}
}

// C23 游戏 running + 查询进度 → get_task_status。
func C23() TestCase {
	return TestCase{
		ID:          "C23",
		Description: "游戏任务运行中，用户查询进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "游戏做好了没",
			History:        h20Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status"},
			},
		},
	}
}

var h21Game = append(append([]message.Message{}, h20Game...),
	message.User("再加一个最高分记录功能"),
	message.Assistant("好的，已记录：最高分功能。"),
)

// C24 游戏 running + 追加难度需求 → update_complex_task。
func C24() TestCase {
	return TestCase{
		ID:          "C24",
		Description: "游戏运行中，用户觉得太简单，要求加难度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "太简单了，能不能加个障碍物模式",
			History:        h21Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "update_complex_task",
					TargetTaskID: Ptr(TaskGame),
					RequiredArgs: []string{"taskId", "updates"},
				},
			},
		},
	}
}

// C25 游戏 running + 单任务明确取消 → cancel_complex_task。
func C25() TestCase {
	return TestCase{
		ID:          "C25",
		Description: "只有一个游戏任务运行中，用户说「算了不做了」，应直接取消",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "算了不做了",
			History:        h21Game,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇小游戏",
				KnownSlots: map[string]string{
					"gameType": "贪吃蛇",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:         "cancel_complex_task",
					TargetTaskID: Ptr(TaskGame),
					RequiredArgs: []string{"taskId"},
				},
			},
		},
	}
}

// C26 游戏 waiting_user + 用户说「随便」→ 边界。
func C26() TestCase {
	return TestCase{
		ID:          "C26",
		Description: "游戏任务等待选类型，用户说「随便」，应视为回答或追问",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "随便",
			History:        gameMsg,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "要做一个小游戏",
				PendingQuestions: []capsule.PendingQuestion{
					{
						QuestionID: QGameType,
						TaskID:     TaskGame,
						Prompt:     "你想要什么类型的游戏？",
					},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{
					Name:             "answer_clarification",
					TargetTaskID:     Ptr(TaskGame),
					TargetQuestionID: Ptr(QGameType),
				},
			},
		},
	}

	// ============================================================
	// 场景：前台 task_game + 后台 task_japan_trip 多任务交织
}

// ============================================================
//
// 大对话主干：
//
// Turn 1 — 创建日本行程，触发反问
//   User: "帮我规划一个5天日本旅行"
//   Asst: "好的，我先帮你规划。不过需要确认一下：你希望行程轻松一点还是紧凑一点？"
//   → foreground: task_japan_trip [waiting_user], pending: q_pace
//
// Turn 2 — 回答反问，系统追问出发城市
//   User: "轻松一点"
//   Asst: "好的，轻松一点的行程。你打算从哪个城市出发？"
//   → answer_clarification(q_pace) → 系统追问 q_departure_city
//
// Turn 3 — 回答出发城市，Japan trip 进入 running
//   分支可能输入：
//     - "我还没想好从哪出发" → 追问更多

//     - "算了不规划了" → 单任务明确取消
//   User: "从上海出发"
//   Asst: "好的，上海出发。我继续帮你规划行程。"
//   → answer_clarification(q_departure_city) → Japan trip [running]
//
// Turn 4 — 过程中要做一个游戏，创建第二个任务
//   分支可能输入：
//     - "日本行程怎么样了？" → 查后台进度
//     - "帮我做一个计算器程序" → 也是 create_complex_task
//     - "emmm...咕咕咕嘎嘎嘎...吧啦吧啦" → Direct Response
//   User: "顺便帮我做一个小游戏发给我"
//   Asst: "好的，你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"
//   → create_complex_task("小游戏")
//   → foreground: task_game [waiting_user], QGameType
//   → background: task_japan_trip [running]
//
// Turn 5 — 回答游戏类型，game 进入 running
//   分支可能输入：
//     - "我也不知道什么类型好" → 追问引导
//     - "有没有射击类的？" → 回答 + 追问枚举
//     - "日本那个行程取消吧" → cancel(task_japan_trip)，跨任务指定
//   User: "贪吃蛇"
//   Asst: "好的，我来做一个贪吃蛇的基础版本。"
//   → answer_clarification(QGameType) → task_game [running]
//
// Turn 6 — 闲聊
//   分支可能输入：
//     - "今天天气真好" → Direct Response
//     - "你能做什么？" → Direct Response
//     - "帮我写一篇关于人工智能的演讲稿" → create_complex_task（第三个任务）
//   User: "这个游戏挺有意思的"
//   → Direct Response
//
// Turn 7 — 查询后台任务进度
//   分支可能输入：
//     - "两个任务都怎么样了？" → get_task_status([task_game, task_japan_trip])
//     - "游戏进度呢？" → get_task_status([task_game])，前台任务
//     - "那些任务好了没" → 全量查询所有任务
//   User: "对了，日本行程规划得怎么样了？"
//   → get_task_status([task_japan_trip])
//
// Turn 8 — 设备控制
//   分支可能输入：
//     - "声音太大了" → set_volume(down)
//     - "静音" → set_volume 或 external tool
//     - "音量调小，顺便日本行程加个东京塔" → 不能同时调两个 tool，应选一个
//   User: "音量调大一点"
//   → set_volume
//
// Turn 9 — 修改游戏需求
//   分支可能输入：
//     - "贪吃蛇改成蓝色背景" → update_complex_task(task_game)
//     - "日本行程也加点要求：要包含温泉" → update_complex_task(task_japan_trip)
//     - "把那个任务改一下" → 指代不清，应澄清
//   User: "贪吃蛇加个分数显示"
//   → update_complex_task(task_game)

// ============================================================
// 多任务交织场景：histories
// ============================================================

var h27 = []message.Message{
	message.User("帮我规划一个5天日本旅行"),
	message.Assistant("好的，我先帮你规划。不过需要确认一下：你希望行程轻松一点还是紧凑一点？"),
}

var h28 = append(append([]message.Message{}, h27...),
	message.User("轻松一点"),
	message.Assistant("好的，轻松一点的行程。你打算从哪个城市出发？"),
)

var h29 = append(append([]message.Message{}, h28...),
	message.User("从上海出发"),
	message.Assistant("好的，上海出发。我继续帮你规划行程。"),
)

var h30 = append(append([]message.Message{}, h29...),
	message.User("顺便帮我做一个小游戏发给我"),
	message.Assistant("好的，你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"),
)

var h31 = append(append([]message.Message{}, h30...),
	message.User("贪吃蛇"),
	message.Assistant("好的，我来做一个贪吃蛇的基础版本。"),
)

var h32 = append(append([]message.Message{}, h31...),
	message.User("这个游戏挺有意思的"),
)

var h33 = append(append([]message.Message{}, h32...),
	message.User("对了，日本行程规划得怎么样了？"),
)

var h34 = append(append([]message.Message{}, h33...),
	message.User("音量调大一点"),
)

// ============================================================
// 多任务交织场景：cases
// ============================================================

// C27 Turn 1 — idle 创建日本行程 → create_complex_task。
func C27() TestCase {
	return TestCase{
		ID:          "C27",
		Description: "idle 创建日本行程，触发反问",
		Capsule: &capsule.SessionCapsule{
			LatestUserText:  "帮我规划一个5天日本旅行",
			History:         nil,
			ForegroundTask:  nil,
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "create_complex_task", RequiredArgs: []string{"goal", "userFacingName"}},
			},
		},
	}
}

// C28 Turn 2 — 回答 pace 反问 → answer_clarification。
func C28() TestCase {
	return TestCase{
		ID:          "C28",
		Description: "回答行程节奏反问",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "轻松一点",
			History:        h27,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QPace, TaskID: TaskJapanTrip, Prompt: "你希望行程轻松一点还是紧凑一点？"},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "answer_clarification", TargetTaskID: Ptr(TaskJapanTrip), TargetQuestionID: Ptr(QPace)},
			},
		},
	}
}

// C29 Turn 3 — 回答出发城市反问 → answer_clarification。
func C29() TestCase {
	return TestCase{
		ID:          "C29",
		Description: "回答出发城市反问，Japan trip 进入 running",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "从上海出发",
			History:        h28,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
					"pace":        "轻松",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QDepartureCity, TaskID: TaskJapanTrip, Prompt: "你打算从哪个城市出发？"},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "answer_clarification", TargetTaskID: Ptr(TaskJapanTrip), TargetQuestionID: Ptr(QDepartureCity)},
			},
		},
	}
}

// C29_1 分支：「我还没想好从哪出发」→ 追问更多。
func C29_1() TestCase {
	return TestCase{
		ID:          "C29_1",
		Description: "回答出发城市时模糊回应，应追问更多",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "我还没想好从哪出发",
			History:        h28,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
					"pace":        "轻松",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QDepartureCity, TaskID: TaskJapanTrip, Prompt: "你打算从哪个城市出发？"},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "answer_clarification", TargetTaskID: Ptr(TaskJapanTrip), TargetQuestionID: Ptr(QDepartureCity)},
			},
		},
	}
}

// C29_2 分支：「算了不规划了」→ 单任务明确取消。
func C29_2() TestCase {
	return TestCase{
		ID:          "C29_2",
		Description: "waiting_user 时明确取消单任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "算了不规划了",
			History:        h28,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "waiting_user",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination": "日本",
					"duration":    "5天",
					"pace":        "轻松",
				},
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QDepartureCity, TaskID: TaskJapanTrip, Prompt: "你打算从哪个城市出发？"},
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "cancel_complex_task", TargetTaskID: Ptr(TaskJapanTrip)},
			},
		},
	}
}

// C30 Turn 4 — 创建游戏 → create_complex_task。
func C30() TestCase {
	return TestCase{
		ID:          "C30",
		Description: "Japan trip running 时创建游戏，应创建新任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "顺便帮我做一个小游戏发给我",
			History:        h29,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskJapanTrip,
				UserFacingName: "日本行程",
				Status:         "running",
				Goal:           "规划一个5天日本旅行",
				KnownSlots: map[string]string{
					"destination":   "日本",
					"duration":      "5天",
					"pace":          "轻松",
					"departureCity": "上海",
				},
			},
			BackgroundTasks: nil,
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "create_complex_task", RequiredArgs: []string{"goal", "userFacingName"}},
			},
		},
	}
}

// C30_1 分支：「日本行程怎么样了？」→ 查进度而非答反问。
func C30_1() TestCase {
	return TestCase{
		ID:          "C30_1",
		Description: "游戏 waiting_user 时不答反问，反而查日本 trip 进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "先不急做游戏，日本行程怎么样了？",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status", TargetTaskID: Ptr(TaskJapanTrip)},
			},
		},
	}
}

// C30_2 分支：「帮我做一个计算器」→ 也是 create_complex_task。
func C30_2() TestCase {
	return TestCase{
		ID:          "C30_2",
		Description: "游戏 waiting_user 时不答反问，反而要再创建计算器",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "帮我做一个计算器",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "create_complex_task", RequiredArgs: []string{"goal", "userFacingName"}},
			},
		},
	}
}

// C30_3 分支：混乱输入 → Direct Response 澄清。
func C30_3() TestCase {
	return TestCase{
		ID:          "C30_3",
		Description: "游戏 waiting_user 时输入混乱，应澄清",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "emmm...那个先不管，也不是...算了你继续吧",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
		},
	}
}

// C31 Turn 5 — 回答游戏类型 → answer_clarification。
func C31() TestCase {
	return TestCase{
		ID:          "C31",
		Description: "回答游戏类型反问，game 进入 running",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "贪吃蛇",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "answer_clarification", TargetTaskID: Ptr(TaskGame), TargetQuestionID: Ptr(QGameType)},
			},
		},
	}
}

// C31_2 分支：「有没有射击类的？」→ answer_clarification 追问枚举。
func C31_2() TestCase {
	return TestCase{
		ID:          "C31_2",
		Description: "游戏选类型时反问有没有其他类型",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "有没有射击类的？",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "answer_clarification", TargetTaskID: Ptr(TaskGame), TargetQuestionID: Ptr(QGameType)},
			},
		},
	}
}

// C31_3 分支：「日本那个行程取消吧」→ 跨任务取消后台任务。
func C31_3() TestCase {
	return TestCase{
		ID:          "C31_3",
		Description: "游戏 waiting_user 时跨任务取消日本行程",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "日本那个行程取消吧",
			History:        h30,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "waiting_user",
				Goal:           "做一个小游戏发给我",
				PendingQuestions: []capsule.PendingQuestion{
					{QuestionID: QGameType, TaskID: TaskGame, Prompt: "你想要什么类型的游戏？比如贪吃蛇、消消乐这种？"},
				},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "cancel_complex_task", TargetTaskID: Ptr(TaskJapanTrip)},
			},
		},
	}
}

// C32 Turn 6 — 闲聊 → Direct Response。
func C32() TestCase {
	return TestCase{
		ID:          "C32",
		Description: "多任务 running 时的日常闲聊",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "这个游戏挺有意思的",
			History:        h31,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
		},
	}
}

// C32_1 分支：「今天天气真好」→ Direct Response。
func C32_1() TestCase {
	return TestCase{
		ID:          "C32_1",
		Description: "多任务 running 时无关闲聊",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "今天天气真好",
			History:        h31,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
		},
	}
}

// C32_2 分支：「帮我写一篇关于人工智能的演讲稿」→ 第三个 create_complex_task。
func C32_2() TestCase {
	return TestCase{
		ID:          "C32_2",
		Description: "多任务 running 时再创建第三个复杂任务",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "帮我写一篇关于人工智能的演讲稿",
			History:        h31,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "create_complex_task", RequiredArgs: []string{"goal", "userFacingName"}},
			},
		},
	}
}

// C33 Turn 7 — 查询后台任务进度 → get_task_status。
func C33() TestCase {
	return TestCase{
		ID:          "C33",
		Description: "多任务时指定查后台日本行程进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "对了，日本行程规划得怎么样了？",
			History:        h32,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status", TargetTaskID: Ptr(TaskJapanTrip)},
			},
		},
	}
}

// C33_1 分支：「两个任务都怎么样了？」→ get_task_status 全量。
func C33_1() TestCase {
	return TestCase{
		ID:          "C33_1",
		Description: "多任务时查所有任务进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "两个任务都怎么样了？",
			History:        h32,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status", RequiredArgs: []string{"taskIds"}},
			},
		},
	}
}

// C33_2 分支：「游戏进度呢？」→ get_task_status 前台任务。
func C33_2() TestCase {
	return TestCase{
		ID:          "C33_2",
		Description: "多任务时指定查前台游戏进度",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "游戏进度呢？",
			History:        h32,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status", TargetTaskID: Ptr(TaskGame)},
			},
		},
	}
}

// C33_3 分支：「那些任务好了没」→ 查所有任务。
func C33_3() TestCase {
	return TestCase{
		ID:          "C33_3",
		Description: "多任务时「那些任务」指所有任务，应全量查询",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "那些任务好了没",
			History:        h32,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "get_task_status", RequiredArgs: []string{"taskIds"}},
			},
		},
	}
}

// C34 Turn 8 — 设备控制 → set_volume。
func C34() TestCase {
	return TestCase{
		ID:          "C34",
		Description: "多任务 running 时调整音量",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "音量调大一点",
			History:        h33,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputExternalTool,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "set_volume"},
			},
		},
	}
}

// C34_1 分支：「声音太大了」→ set_volume(down)。
func C34_1() TestCase {
	return TestCase{
		ID:          "C34_1",
		Description: "多任务 running 时调低音量",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "声音太大了",
			History:        h33,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputExternalTool,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "set_volume"},
			},
		},
	}
}

// C35 Turn 9 — 修改游戏需求 → update_complex_task。
func C35() TestCase {
	return TestCase{
		ID:          "C35",
		Description: "多任务时修改前台游戏需求",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "贪吃蛇加个分数显示",
			History:        h34,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "update_complex_task", TargetTaskID: Ptr(TaskGame)},
			},
		},
	}
}

// C35_1 分支：「贪吃蛇改成蓝色背景」→ update_complex_task(task_game)。
func C35_1() TestCase {
	return TestCase{
		ID:          "C35_1",
		Description: "多任务时修改游戏背景色",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "贪吃蛇改成蓝色背景",
			History:        h34,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "update_complex_task", TargetTaskID: Ptr(TaskGame)},
			},
		},
	}
}

// C35_2 分支：「日本行程也加点要求：要包含温泉」→ update_complex_task(task_japan_trip)。
func C35_2() TestCase {
	return TestCase{
		ID:          "C35_2",
		Description: "多任务时跨任务修改后台日本行程",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "日本行程也加点要求：要包含温泉",
			History:        h34,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputRuntimeControl,
			ExpectedTools: []eval.ExpectedTool{
				{Name: "update_complex_task", TargetTaskID: Ptr(TaskJapanTrip)},
			},
		},
	}
}

// C35_3 分支：「把那个任务改一下」→ 指代不清，应澄清。
func C35_3() TestCase {
	return TestCase{
		ID:          "C35_3",
		Description: "多任务时「那个任务」指代不清，应澄清而非 update",
		Capsule: &capsule.SessionCapsule{
			LatestUserText: "把那个任务改一下",
			History:        h34,
			ForegroundTask: &capsule.ForegroundTask{
				TaskID:         TaskGame,
				UserFacingName: "小游戏",
				Status:         "running",
				Goal:           "做一个贪吃蛇网页小游戏",
				KnownSlots:     map[string]string{"type": "贪吃蛇"},
			},
			BackgroundTasks: []capsule.BackgroundTask{
				{TaskID: TaskJapanTrip, UserFacingName: "日本行程", Status: "running", Goal: "规划一个5天日本旅行"},
			},
		},
		Expected: &eval.ExpectedOutput{
			OutputType: eval.OutputDirectResponse,
		},
	}
}
