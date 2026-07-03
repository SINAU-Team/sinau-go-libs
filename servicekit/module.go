package servicekit

import (
	"context"
	"time"

	"github.com/SINAU-Team/sinau/libs/apperr"
	"github.com/SINAU-Team/sinau/libs/cache"
	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/SINAU-Team/sinau/libs/database"
	"github.com/SINAU-Team/sinau/libs/inbox"
	"github.com/SINAU-Team/sinau/libs/kafka"
	"github.com/SINAU-Team/sinau/libs/middleware"
	"github.com/SINAU-Team/sinau/libs/outbox"
	"github.com/SINAU-Team/sinau/libs/response"
	"github.com/SINAU-Team/sinau/libs/saga"
	"github.com/SINAU-Team/sinau/libs/types"
	confluentKafka "github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

// Options configures optional servicekit components.
type Options struct {
	EnableKafka     bool
	EnableOutbox    bool
	EnableConsumer  bool
	OutboxLockedBy  string
}

// DefaultOptions returns sensible defaults for a microservice.
func DefaultOptions(serviceName string) Options {
	return Options{
		EnableKafka:    true,
		EnableOutbox:   true,
		EnableConsumer: true,
		OutboxLockedBy: serviceName + "-outbox",
	}
}

// CoreModule provides shared infrastructure for SINAU microservices.
func CoreModule(opts Options) fx.Option {
	providers := []fx.Option{
		fx.Provide(config.Load),
		fx.Provide(database.NewDatabase),
		fx.Provide(cache.NewCache),
		fx.Provide(inbox.NewStore),
		fx.Provide(outbox.NewStore),
		fx.Provide(ProvideSagaManager),
		fx.Provide(NewGinEngine),
		fx.Provide(NewRouterGroup),
		fx.Invoke(RegisterHTTPServer),
	}

	if opts.EnableKafka {
		providers = append(providers,
			fx.Provide(kafka.NewKafkaProducer),
			fx.Provide(kafka.NewProducerService),
			fx.Provide(kafka.NewHandlerRegistry),
			fx.Provide(ProvideIdempotencyChecker),
			fx.Provide(kafka.NewConsumer),
		)
		if opts.EnableConsumer {
			providers = append(providers, fx.Invoke(func(_ *confluentKafka.Consumer) {}))
		}
	}

	if opts.EnableOutbox && opts.EnableKafka {
		providers = append(providers, fx.Invoke(func(lc fx.Lifecycle, store *outbox.Store, ps *kafka.ProducerService, cfg *config.Config) {
			StartOutboxDispatcher(lc, store, ps, cfg.App.Name, opts.OutboxLockedBy)
		}))
	}

	return fx.Module("servicekit", providers...)
}

func ProvideIdempotencyChecker(ca *cache.Implement) kafka.IdempotencyChecker {
	return kafka.NewRedisIdempotencyChecker(ca.RDB())
}

func ProvideSagaManager(ca *cache.Implement) *saga.Manager {
	return saga.NewManager(ca.RDB())
}

type ginParams struct {
	fx.In
	Config *config.Config
}

func NewGinEngine(p ginParams) *gin.Engine {
	if p.Config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestContextMiddleware())
	r.Use(middleware.ErrorHandler())
	return r
}

type routerParams struct {
	fx.In
	Engine *gin.Engine
	Config *config.Config
	DB     *gorm.DB
}

func NewRouterGroup(p routerParams) *types.RouterGroup {
	g := p.Engine.Group(p.Config.App.ContextPath)
	g.GET("/ping", func(c *gin.Context) {
		response.New(c).WithData(gin.H{"status": "ok"}).OK()
	})
	g.GET("/health", func(c *gin.Context) {
		if err := database.HealthCheck(p.DB); err != nil {
			_ = c.Error(apperr.WithMessage("SERVICE_UNAVAILABLE", err.Error()))
			return
		}
		response.New(c).WithData(gin.H{"status": "healthy", "service": p.Config.App.Name}).OK()
	})
	return &types.RouterGroup{RouterGroup: g}
}

type serverParams struct {
	fx.In
	Engine    *gin.Engine
	Config    *config.Config
	Lifecycle fx.Lifecycle
}

func RegisterHTTPServer(p serverParams) {
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				addr := ":" + p.Config.App.Port
				log.Info().Str("port", p.Config.App.Port).Str("service", p.Config.App.Name).Msg("HTTP server starting")
				if err := p.Engine.Run(addr); err != nil {
					log.Error().Err(err).Msg("HTTP server stopped")
				}
			}()
			return nil
		},
	})
}

// StartOutboxDispatcher runs a background worker that publishes pending outbox events.
func StartOutboxDispatcher(lc fx.Lifecycle, store *outbox.Store, ps *kafka.ProducerService, serviceName, lockedBy string) {
	dispatcher := outbox.NewDispatcher(store, ps, outbox.WithLockedBy(lockedBy))
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				ticker := time.NewTicker(2 * time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						n, err := dispatcher.DispatchOnce(context.Background())
						if err != nil {
							log.Error().Err(err).Str("service", serviceName).Msg("outbox dispatch error")
						} else if n > 0 {
							log.Debug().Int("count", n).Str("service", serviceName).Msg("outbox events published")
						}
					}
				}
			}()
			log.Info().Str("service", serviceName).Msg("outbox dispatcher started")
			return nil
		},
	})
}
