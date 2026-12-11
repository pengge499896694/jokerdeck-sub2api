package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	financeHandler "github.com/Wei-Shaw/sub2api/internal/handler/finance"
	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
)

// AdminHandlers contains all admin-related HTTP handlers
type AdminHandlers struct {
	Dashboard              *admin.DashboardHandler
	User                   *admin.UserHandler
	Group                  *admin.GroupHandler
	Account                *admin.AccountHandler
	Announcement           *admin.AnnouncementHandler
	Feedback               *admin.FeedbackHandler
	DataManagement         *admin.DataManagementHandler
	Backup                 *admin.BackupHandler
	OAuth                  *admin.OAuthHandler
	OpenAIOAuth            *admin.OpenAIOAuthHandler
	GeminiOAuth            *admin.GeminiOAuthHandler
	AntigravityOAuth       *admin.AntigravityOAuthHandler
	GrokOAuth              *admin.GrokOAuthHandler
	CNProvider             *admin.CNProviderHandler
	Proxy                  *admin.ProxyHandler
	Redeem                 *admin.RedeemHandler
	Promo                  *admin.PromoHandler
	Setting                *admin.SettingHandler
	Ops                    *admin.OpsHandler
	System                 *admin.SystemHandler
	Subscription           *admin.SubscriptionHandler
	Usage                  *admin.UsageHandler
	UserAttribute          *admin.UserAttributeHandler
	ErrorPassthrough       *admin.ErrorPassthroughHandler
	TLSFingerprintProfile  *admin.TLSFingerprintProfileHandler
	Plugin                 *admin.PluginHandler
	APIKey                 *admin.AdminAPIKeyHandler
	ScheduledTest          *admin.ScheduledTestHandler
	AccountHealthSweep     *admin.AccountHealthSweepHandler
	Channel                *admin.ChannelHandler
	ChannelMonitor         *admin.ChannelMonitorHandler
	ChannelMonitorTemplate *admin.ChannelMonitorRequestTemplateHandler
	ContentModeration      *admin.ContentModerationHandler
	PromptAudit            *securityaudit.PromptAdminHandler
	Payment                *admin.PaymentHandler
	Affiliate              *admin.AffiliateHandler
	Compliance             *admin.ComplianceHandler
	AuditLog               *admin.AuditLogHandler
	XianyuRecharge         *admin.XianyuRechargeHandler
	ConversationLog        *ConversationLogHandler
}

// Handlers contains all HTTP handlers
type Handlers struct {
	Auth                 *AuthHandler
	User                 *UserHandler
	MCPOAuth             *MCPOAuthHandler
	APIKey               *APIKeyHandler
	Usage                *UsageHandler
	Redeem               *RedeemHandler
	Subscription         *SubscriptionHandler
	Announcement         *AnnouncementHandler
	Feedback             *FeedbackHandler
	Finance              *financeHandler.Handler
	ChannelMonitor       *ChannelMonitorUserHandler
	ChannelMonitorV2     *ChannelMonitorV2Handler
	AccountHealthMonitor *AccountHealthMonitorHandler
	Admin                *AdminHandlers
	Gateway              *GatewayHandler
	OpenAIGateway        *OpenAIGatewayHandler
	Setting              *SettingHandler
	Totp                 *TotpHandler
	Passkey              *PasskeyHandler
	Payment              *PaymentHandler
	PaymentWebhook       *PaymentWebhookHandler
	AvailableChannel     *AvailableChannelHandler
	ModelPlaza           *ModelPlazaHandler
	AsyncImage           *AsyncImageHandler
	BatchImage           *BatchImageHandler
	XianyuRecharge       *XianyuRechargeHandler
	ConversationLog      *ConversationLogHandler
	Canvas               *CanvasHandler
	CanvasNetwork        *CanvasNetworkHandler
}

// BuildInfo contains build-time information
type BuildInfo struct {
	Version   string
	BuildType string // "source" for manual builds, "release" for CI builds
}
