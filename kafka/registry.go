package kafka

import (
	"context"
	"sync"

	"github.com/confluentinc/confluent-kafka-go/kafka"
)

type TopicHandler func(ctx context.Context, msg *kafka.Message) error

type HandlerRegistry struct {
	handlers map[string]TopicHandler
	mu       sync.RWMutex
}

func NewHandlerRegistry() *HandlerRegistry {
	return &HandlerRegistry{
		handlers: make(map[string]TopicHandler),
	}
}

func (r *HandlerRegistry) Register(topic string, handler TopicHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.handlers[topic] = handler
}

func (r *HandlerRegistry) Get(topic string) (TopicHandler, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	h, ok := r.handlers[topic]
	return h, ok
}
