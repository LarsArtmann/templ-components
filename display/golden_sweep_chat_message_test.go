package display

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
	"github.com/larsartmann/templ-components/utils/golden"
)

func TestGoldenSweepChatMessage(t *testing.T) {
	t.Parallel()

	golden.AssertSnapshots(t, []golden.Snapshot{
		{
			Name: "chat_message_assistant",
			HTML: utils.Render(t, ChatMessage(ChatMessageProps{
				BaseProps: utils.BaseProps{ID: "msg-1"},
				Role:      ChatRoleAssistant,
				Name:      "Assistant",
				Timestamp: "09:41",
				Text:      "Here is the answer with two lines.\nSecond line.",
			})),
		},
		{
			Name: "chat_message_user_pending",
			HTML: utils.Render(t, ChatMessage(ChatMessageProps{
				BaseProps: utils.BaseProps{ID: "msg-2"},
				Role:      ChatRoleUser,
				Name:      "You",
				Text:      "Can you shorten that?",
				Pending:   true,
				Actions:   templ.Raw(`<button type="button">Copy</button>`),
			})),
		},
		{
			Name: "chat_message_rich_content",
			HTML: utils.Render(t, ChatMessage(ChatMessageProps{
				BaseProps: utils.BaseProps{ID: "msg-3"},
				Role:      ChatRoleAssistant,
				Name:      "Assistant",
				Content:   templ.Raw(`<div><p>Summary</p><ul><li>One</li></ul></div>`),
				Avatar:    templ.Raw(`<span class="inline-flex h-8 w-8 items-center justify-center rounded-full bg-gray-200 dark:bg-gray-700">A</span>`),
			})),
		},
		{
			Name: "chat_message_system",
			HTML: utils.Render(t, ChatMessage(ChatMessageProps{
				Role: ChatRoleSystem,
				Text: "Conversation started",
			})),
		},
	})
}
