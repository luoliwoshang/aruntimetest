package message

// Role 消息角色。
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleSystem    Role = "system"
)

// Message 一条对话消息。
type Message struct {
	Role    Role
	Content string
}

// User 创建一条 user 消息。
func User(content string) Message {
	return Message{Role: RoleUser, Content: content}
}

// Assistant 创建一条 assistant 消息。
func Assistant(content string) Message {
	return Message{Role: RoleAssistant, Content: content}
}

// System 创建一条 system 消息。
func System(content string) Message {
	return Message{Role: RoleSystem, Content: content}
}
