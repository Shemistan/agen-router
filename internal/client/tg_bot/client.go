package tg_bot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/Shemistan/agen-router/internal/models"
	"github.com/Shemistan/agen-router/internal/utils/logger"
	"github.com/Shemistan/agen-router/internal/utils/recovery"
)

// Client encapsulates work with the Telegram Bot API.
type Client struct {
	api *tgbotapi.BotAPI
}

// New creates a Telegram bot client.
func New(token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("bot token is required")
	}

	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("init bot api: %w", err)
	}

	return &Client{api: api}, nil
}

// StartPolling starts receiving Telegram updates and sends them to the returned channel.
func (c *Client) StartPolling(ctx context.Context) <-chan models.BotUpdate {
	out := make(chan models.BotUpdate)

	go func() {
		defer recovery.RecoverGoroutine(ctx, "telegram-bot-polling")
		defer close(out)

		updateConfig := tgbotapi.NewUpdate(0)
		updateConfig.Timeout = 30

		updates := c.api.GetUpdatesChan(updateConfig)
		defer c.api.StopReceivingUpdates()

		for {
			select {
			case <-ctx.Done():
				return
			case update, ok := <-updates:
				if !ok {
					return
				}

				func() {
					defer recovery.RecoverGoroutine(ctx, "telegram-bot-update-processing")

					if update.CallbackQuery != nil && update.CallbackQuery.Message != nil {
						select {
						case out <- models.BotUpdate{
							ChatID:       update.CallbackQuery.Message.Chat.ID,
							UserID:       update.CallbackQuery.From.ID,
							CallbackData: update.CallbackQuery.Data,
							MessageID:    update.CallbackQuery.Message.MessageID,
						}:
						case <-ctx.Done():
						}
						return
					}

					if update.Message == nil {
						return
					}

					select {
					case out <- models.BotUpdate{
						ChatID:    update.Message.Chat.ID,
						UserID:    update.Message.From.ID,
						Text:      strings.TrimSpace(update.Message.Text),
						MessageID: update.Message.MessageID,
					}:
					case <-ctx.Done():
					}
				}()
			}
		}
	}()

	return out
}

// ApplyActions executes BotActions sequentially.
func (c *Client) ApplyActions(ctx context.Context, actions []models.BotAction) {
	for _, action := range actions {
		if ctx.Err() != nil {
			return
		}
		if err := c.applyAction(action); err != nil {
			logger.Error(ctx, "failed to apply action:", action.Type, action.ChatID, err)
		}
	}
}

func (c *Client) applyAction(action models.BotAction) error {
	switch action.Type {
	case models.BotActionSendMessage:
		return c.sendMessage(action)
	case models.BotActionSetKeyboard:
		return c.sendKeyboard(action)
	case models.BotActionSendInlineKeyboard:
		return c.sendInlineKeyboard(action)
	case models.BotActionEditMessageText:
		return c.editMessageText(action)
	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func (c *Client) sendMessage(action models.BotAction) error {
	msg := tgbotapi.NewMessage(action.ChatID, action.Message)
	_, err := c.api.Send(msg)
	return err
}

func (c *Client) sendKeyboard(action models.BotAction) error {
	text := action.Message
	if text == "" {
		text = "Choose an action:"
	}

	rows := make([][]tgbotapi.KeyboardButton, 0, len(action.Keyboard))
	for _, row := range action.Keyboard {
		btnRow := make([]tgbotapi.KeyboardButton, 0, len(row))
		for _, btn := range row {
			btnRow = append(btnRow, tgbotapi.NewKeyboardButton(btn))
		}
		rows = append(rows, btnRow)
	}

	msg := tgbotapi.NewMessage(action.ChatID, text)
	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(rows...)
	_, err := c.api.Send(msg)
	return err
}

func (c *Client) sendInlineKeyboard(action models.BotAction) error {
	rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(action.InlineKeyboard))
	for _, row := range action.InlineKeyboard {
		btnRow := make([]tgbotapi.InlineKeyboardButton, 0, len(row))
		for _, btn := range row {
			btnRow = append(btnRow, tgbotapi.NewInlineKeyboardButtonData(btn.Text, btn.Data))
		}
		rows = append(rows, btnRow)
	}

	msg := tgbotapi.NewMessage(action.ChatID, action.Message)
	markup := tgbotapi.NewInlineKeyboardMarkup(rows...)
	msg.ReplyMarkup = markup
	_, err := c.api.Send(msg)
	return err
}

func (c *Client) editMessageText(action models.BotAction) error {
	edit := tgbotapi.NewEditMessageText(action.ChatID, action.MessageID, action.Message)
	_, err := c.api.Send(edit)
	return err
}

// SendMessage sends a plain text message to a chat.
func (c *Client) SendMessage(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := c.api.Send(msg)
	return err
}
