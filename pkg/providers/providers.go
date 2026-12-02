// Package providers is the public API for writing Dolphin service providers.
//
// Apps generated with `dolphin make:provider` implement ServiceProvider from
// this package; internal/providers cannot be imported outside Dolphin.
package providers

import "github.com/mrhoseah/dolphin/internal/providers"

// Provider interfaces and the data types they use.
type (
	ServiceProvider      = providers.ServiceProvider
	EmailProvider        = providers.EmailProvider
	NotificationProvider = providers.NotificationProvider
	StorageProvider      = providers.StorageProvider
	CacheProvider        = providers.CacheProvider
	QueueProvider        = providers.QueueProvider
	SearchProvider       = providers.SearchProvider
	PaymentProvider      = providers.PaymentProvider
	SMSProvider          = providers.SMSProvider
	SocialProvider       = providers.SocialProvider
	AnalyticsProvider    = providers.AnalyticsProvider
	LogProvider          = providers.LogProvider
	ConfigProvider       = providers.ConfigProvider
	DatabaseProvider     = providers.DatabaseProvider
	SecurityProvider     = providers.SecurityProvider
	MonitoringProvider   = providers.MonitoringProvider
	Notification         = providers.Notification
	Job                  = providers.Job
	SearchResult         = providers.SearchResult
	Payment              = providers.Payment
	SocialUser           = providers.SocialUser
	AnalyticsMetrics     = providers.AnalyticsMetrics
	Transaction          = providers.Transaction
	HealthStatus         = providers.HealthStatus
	MonitoringMetrics    = providers.MonitoringMetrics
	EventProvider        = providers.EventProvider

	// ServiceContainer resolves services registered by providers.
	ServiceContainer = providers.ServiceContainer
	// ProviderManager registers and boots providers in priority order.
	ProviderManager = providers.ProviderManager
)

// NewServiceContainer creates an empty service container.
func NewServiceContainer() *ServiceContainer { return providers.NewServiceContainer() }

// NewProviderManager creates a provider manager.
func NewProviderManager() *ProviderManager { return providers.NewProviderManager() }
