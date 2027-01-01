package display

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/templ-components/utils"
)

func TestChatMessageRender(t *testing.T) {
	t.Parallel()

	t.Run("zero role renders the assistant bubble", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{Text: "Hello there"}))
		utils.AssertContains(t, output, `data-tc-chat-role="assistant"`)
		utils.AssertContains(t, output, "bg-gray-100")
		utils.AssertContains(t, output, "rounded-es-sm")
		utils.AssertContains(t, output, `aria-label="Assistant message"`)
		utils.AssertContains(t, output, "Hello there")
		utils.AssertNotContains(t, output, "aria-busy")
	})

	t.Run("user role mirrors the alignment and accent bubble", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			Role: ChatRoleUser,
			Name: "Ada",
			Text: "Hi!",
		}))
		utils.AssertContains(t, output, `data-tc-chat-role="user"`)
		utils.AssertContains(t, output, "flex-row-reverse")
		utils.AssertContains(t, output, "bg-accent-600")
		utils.AssertContains(t, output, "rounded-ee-sm")
		utils.AssertContains(t, output, `aria-label="Ada message"`)
		utils.AssertContains(t, output, "Ada")
	})

	t.Run("unknown role degrades to assistant", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			Role: ChatRole("bogus"),
			Text: "fallback",
		}))
		utils.AssertContains(t, output, `data-tc-chat-role="assistant"`)
		utils.AssertNotContains(t, output, `data-tc-chat-role="bogus"`)
	})

	t.Run("metadata timestamps and slots render", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			Role:      ChatRoleAssistant,
			Name:      "Copilot",
			Timestamp: "2 min ago",
			Content:   templ.Raw("<p><strong>Rich</strong> content</p>"),
			Avatar:    templ.Raw(`<span data-avatar="1">A</span>`),
			Actions:   templ.Raw(`<button data-action="copy">Copy</button>`),
		}))
		utils.AssertContains(t, output, "Copilot")
		utils.AssertContains(t, output, "2 min ago")
		utils.AssertContains(t, output, "<strong>Rich</strong> content")
		utils.AssertContains(t, output, `data-avatar="1"`)
		utils.AssertContains(t, output, `data-action="copy"`)
	})

	t.Run("pending sets aria-busy and a motion-safe pulse", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			Role:    ChatRoleAssistant,
			Text:    "Thinking…",
			Pending: true,
		}))
		utils.AssertContains(t, output, `aria-busy="true"`)
		utils.AssertContains(t, output, "animate-pulse")
		utils.AssertContains(t, output, "motion-reduce:animate-none")
	})

	t.Run("system role renders a centered note without a bubble", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			Role: ChatRoleSystem,
			Text: "Conversation started",
		}))
		utils.AssertContains(t, output, `data-tc-chat-role="system"`)
		utils.AssertContains(t, output, "text-center")
		utils.AssertContains(t, output, "Conversation started")
		utils.AssertNotContains(t, output, "<article")
	})

	t.Run("propagates base props", func(t *testing.T) {
		t.Parallel()
		output := utils.Render(t, ChatMessage(ChatMessageProps{
			BaseProps: utils.BaseProps{
				ID:        "msg-1",
				Class:     "mt-4",
				AriaLabel: "Greeting from Ada",
				Attrs:     templ.Attributes{"data-msg": "1"},
			},
			Role: ChatRoleUser,
			Text: "Hey",
		}))
		utils.AssertContains(t, output, `id="msg-1"`)
		utils.AssertContains(t, output, "mt-4")
		utils.AssertContains(t, output, `aria-label="Greeting from Ada"`)
		utils.AssertContains(t, output, `data-msg="1"`)
	})
}

func TestChatRoleHelpers(t *testing.T) {
	t.Parallel()

	if got := chatRole(""); got != ChatRoleAssistant {
		t.Errorf("chatRole(\"\") = %q, want assistant", got)
	}
	if got := chatRole(ChatRole("bogus")); got != ChatRoleAssistant {
		t.Errorf("chatRole(bogus) = %q, want assistant", got)
	}
	if got := chatRole(ChatRoleUser); got != ChatRoleUser {
		t.Errorf("chatRole(user) = %q, want user", got)
	}

	if got := chatMessageLabel(ChatMessageProps{}, ChatRoleUser); got != "User message" {
		t.Errorf("default user label = %q", got)
	}
	if got := chatMessageLabel(ChatMessageProps{Name: "Ada"}, ChatRoleUser); got != "Ada message" {
		t.Errorf("named label = %q", got)
	}
	if !ChatRoleIsValid(ChatRoleSystem) || ChatRoleIsValid(ChatRole("bogus")) {
		t.Error("ChatRoleIsValid broke")
	}
}
