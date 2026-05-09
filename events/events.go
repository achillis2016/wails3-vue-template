package events

// 事件名常量 — 集中管理，避免散落字符串。
// 新增事件在此定义常量，然后通过 application.RegisterEvent[T](Name) 注册。

const (
	Time          = "time"           // 每秒推送当前时间
	ConfirmClose  = "confirm-close"  // 窗口关闭确认（Go → 前端）
	CloseConfirmed = "close-confirmed" // 确认关闭（前端 → Go）
)
