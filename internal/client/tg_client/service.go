package tg_client

import (
	"context"
	"fmt"

	"github.com/Shemistan/agen-router/internal/client/node_client"
	"github.com/Shemistan/agen-router/internal/client/tg_bot"
	"github.com/Shemistan/agen-router/internal/models"
	"github.com/Shemistan/agen-router/internal/service"
	"github.com/Shemistan/agen-router/internal/utils/logger"
)

const (
	btnCheckMain = "🏠 Check Main"
	btnCheckNode = "🔗 Check Node"
)

// Service handles incoming Telegram updates.
type Service struct {
	bot         *tg_bot.Client
	userManager service.UserManager
	nodeClient  *node_client.Client
}

// New creates a new Telegram client service.
func New(
	bot *tg_bot.Client,
	userManager service.UserManager,
	nodeClient *node_client.Client,
) *Service {
	return &Service{
		bot:         bot,
		userManager: userManager,
		nodeClient:  nodeClient,
	}
}

// HandleUpdate processes a single normalized Telegram update.
func (s *Service) HandleUpdate(ctx context.Context, update models.BotUpdate) {
	switch {
	case update.Text == "/start":
		if _, err := s.userManager.CreateUser(ctx, update.UserID); err != nil {
			logger.Error(ctx, "CreateUser error:", err)
		}
		s.showMainMenu(ctx, update)

	case update.Text == btnCheckMain:
		s.handleCheckMain(ctx, update)

	case update.Text == btnCheckNode:
		s.handleCheckNode(ctx, update)

	default:
		s.showMainMenu(ctx, update)
	}
}

// showMainMenu sends the main menu with health check buttons.
func (s *Service) showMainMenu(ctx context.Context, update models.BotUpdate) {
	actions := []models.BotAction{
		{
			Type:    models.BotActionSetKeyboard,
			ChatID:  update.ChatID,
			Message: "Choose an action:",
			Keyboard: [][]string{
				{btnCheckMain, btnCheckNode},
			},
		},
	}
	s.bot.ApplyActions(ctx, actions)
}

// handleCheckMain responds with main service health status.
func (s *Service) handleCheckMain(ctx context.Context, update models.BotUpdate) {
	s.sendText(ctx, update.ChatID, "✅ Main service is healthy")
}

// handleCheckNode calls the node service health endpoint and reports the result.
func (s *Service) handleCheckNode(ctx context.Context, update models.BotUpdate) {
	if s.nodeClient == nil {
		s.sendText(ctx, update.ChatID, "❌ Node service is not configured")
		return
	}

	var text string
	if err := s.nodeClient.CheckHealth(ctx); err != nil {
		text = fmt.Sprintf("❌ Node is unhealthy: %v", err)
		logger.Warning(ctx, "node health check failed:", err)
	} else {
		text = "✅ Node service is healthy"
	}
	s.sendText(ctx, update.ChatID, text)
}

func (s *Service) sendText(ctx context.Context, chatID int64, text string) {
	actions := []models.BotAction{
		{
			Type:    models.BotActionSendMessage,
			ChatID:  chatID,
			Message: text,
		},
	}
	s.bot.ApplyActions(ctx, actions)
}
