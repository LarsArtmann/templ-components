package display

// ChatRole identifies who authored a chat message. The zero value and any
// unknown value render as ChatRoleAssistant, the neutral left-aligned bubble.
type ChatRole string

const (
	// ChatRoleUser is the human participant's message (accent bubble,
	// aligned to the inline end).
	ChatRoleUser ChatRole = "user"
	// ChatRoleAssistant is the assistant's message (neutral bubble, aligned
	// to the inline start). The default for an unset role.
	ChatRoleAssistant ChatRole = "assistant"
	// ChatRoleSystem is a centered transcript note (no bubble, no avatar).
	ChatRoleSystem ChatRole = "system"
)

// ChatRoleIsValid reports whether r is one of the defined chat roles.
func ChatRoleIsValid(r ChatRole) bool {
	return r == ChatRoleUser || r == ChatRoleAssistant || r == ChatRoleSystem
}

// chatRole resolves a role, degrading empty and unknown values to the
// assistant role.
func chatRole(r ChatRole) ChatRole {
	if ChatRoleIsValid(r) {
		return r
	}

	return ChatRoleAssistant
}

// chatRoleLabel is the human-readable fallback author name.
func chatRoleLabel(r ChatRole) string {
	switch r {
	case ChatRoleUser:
		return "User"
	case ChatRoleAssistant:
		return "Assistant"
	case ChatRoleSystem:
		return "System"
	default:
		return "Assistant"
	}
}

// chatMessageLabel resolves the article's accessible name: the explicit
// AriaLabel, else the author name (or role label) plus " message".
func chatMessageLabel(props ChatMessageProps, role ChatRole) string {
	if props.AriaLabel != "" {
		return props.AriaLabel
	}

	name := props.Name
	if name == "" {
		name = chatRoleLabel(role)
	}

	return name + " message"
}

// chatMessageBubbleClass returns the bubble surface for a role. Each branch
// stays on one line so the dark-mode guard sees every light class beside its
// dark counterpart.
func chatMessageBubbleClass(role ChatRole) string {
	if role == ChatRoleUser {
		return "max-w-full whitespace-pre-wrap break-words rounded-2xl rounded-ee-sm bg-accent-600 px-4 py-2.5 text-start text-sm text-white dark:bg-accent-500"
	}

	return "max-w-full whitespace-pre-wrap break-words rounded-2xl rounded-es-sm bg-gray-100 px-4 py-2.5 text-start text-sm text-gray-900 dark:bg-gray-800 dark:text-gray-100"
}
