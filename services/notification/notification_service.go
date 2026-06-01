package notification

import (
	"context"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// NotificationService 封装 Wails 原生系统通知功能。
// 通过 Wails Service 生命周期接口管理通知分类和响应回调。
type NotificationService struct {
	notifier *notifications.NotificationService
}

func New(notifier *notifications.NotificationService) *NotificationService {
	return &NotificationService{notifier: notifier}
}

// ServiceStartup 在服务启动时注册交互分类和响应回调
func (s *NotificationService) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	s.registerCategory()
	s.setupResponseHandler()
	return nil
}

func (s *NotificationService) ServiceShutdown() error {
	return nil
}

// 注册交互式通知分类（带操作按钮和回复框）
func (s *NotificationService) registerCategory() {
	category := notifications.NotificationCategory{
		ID: "demo-interactive",
		Actions: []notifications.NotificationAction{
			{ID: "APPROVE", Title: "通过"},
			{ID: "REJECT", Title: "驳回", Destructive: true},
		},
		HasReplyField:    true,
		ReplyPlaceholder: "在此输入回复内容...",
		ReplyButtonTitle: "提交",
	}
	if err := s.notifier.RegisterNotificationCategory(category); err != nil {
		slog.Error("register notification category failed", "error", err)
	}
}

// 设置通知响应回调，将用户操作推送给前端
func (s *NotificationService) setupResponseHandler() {
	s.notifier.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			slog.Error("notification response error", "error", result.Error)
			return
		}
		resp := result.Response
		slog.Info("notification response received",
			"id", resp.ID,
			"action", resp.ActionIdentifier,
			"text", resp.UserText)
		application.Get().Event.Emit("notification-clicked", resp)
	})
}

// SendBasic 发送基础通知
func (s *NotificationService) SendBasic(title, body string) error {
	slog.Info("sending basic notification", "title", title)
	return s.notifier.SendNotification(notifications.NotificationOptions{
		ID:    "basic-demo",
		Title: title,
		Body:  body,
	})
}

// SendWithSubtitle 发送带副标题的通知
func (s *NotificationService) SendWithSubtitle(title, subtitle, body string) error {
	slog.Info("sending notification with subtitle", "title", title, "subtitle", subtitle)
	return s.notifier.SendNotification(notifications.NotificationOptions{
		ID:       "subtitle-demo",
		Title:    title,
		Subtitle: subtitle,
		Body:     body,
	})
}

// SendInteractive 发送带操作按钮和回复框的交互式通知
func (s *NotificationService) SendInteractive(title, body string) error {
	slog.Info("sending interactive notification", "title", title)
	return s.notifier.SendNotificationWithActions(notifications.NotificationOptions{
		ID:         "interactive-demo",
		Title:      title,
		Body:       body,
		CategoryID: "demo-interactive",
	})
}
