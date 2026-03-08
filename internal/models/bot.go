package models

// BotUpdate — normalized update from Telegram.
type BotUpdate struct {
	ChatID       int64
	UserID       int64
	Text         string
	CallbackData string
	MessageID    int
}

// BotActionType enumerates possible Telegram client actions.
type BotActionType string

const (
	BotActionSendMessage        BotActionType = "send_message"
	BotActionSetKeyboard        BotActionType = "set_reply_keyboard"
	BotActionSendInlineKeyboard BotActionType = "send_inline_keyboard"
	BotActionEditMessageText    BotActionType = "edit_message_text"
)

// BotAction describes an action for the Telegram client to execute.
type BotAction struct {
	Type BotActionType

	ChatID  int64
	UserID  int64
	Message string

	Keyboard       [][]string
	InlineKeyboard [][]InlineKeyboardButton
	MessageID      int
}

// InlineKeyboardButton describes an inline keyboard button.
type InlineKeyboardButton struct {
	Text string
	Data string
}
