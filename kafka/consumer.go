package kafka

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/SINAU-Team/sinau/libs/config"
	"github.com/SINAU-Team/sinau/libs/inbox"
	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/google/uuid"
	"go.uber.org/fx"
)

type ConsumerParams struct {
	fx.In

	Cfg      *config.Config
	Lc       fx.Lifecycle
	Registry *HandlerRegistry
	Checker  IdempotencyChecker
	Inbox    *inbox.Store `optional:"true"`
}

func NewConsumer(p ConsumerParams) (*kafka.Consumer, error) {
	kafkaConfig := p.Cfg.Kafka
	var brokers []string
	for _, s := range kafkaConfig.BrokerURLs {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		brokers = append(brokers, s)
	}
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka broker urls is empty")
	}
	bootstrapServers := strings.Join(brokers, ",")

	groupID := strings.TrimSpace(kafkaConfig.ExamConfig.GroupID)
	if groupID == "" {
		groupID = "service_server"
	}

	cfg := kafka.ConfigMap{
		"bootstrap.servers":  bootstrapServers,
		"group.id":           groupID,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	}

	securityProto := strings.TrimSpace(kafkaConfig.SecurityProto)
	if securityProto != "" {
		_ = cfg.SetKey("security.protocol", securityProto)
	}

	username := strings.TrimSpace(kafkaConfig.Username)
	password := strings.TrimSpace(kafkaConfig.Password)
	if username != "" {
		_ = cfg.SetKey("sasl.username", username)
	}
	if password != "" {
		_ = cfg.SetKey("sasl.password", password)
	}
	if (username != "" || password != "") && strings.HasPrefix(strings.ToUpper(securityProto), "SASL_") {
		_ = cfg.SetKey("sasl.mechanisms", "PLAIN")
	}

	clientID := strings.TrimSpace(kafkaConfig.ClientID)
	if clientID != "" {
		_ = cfg.SetKey("client.id", clientID)
	}

	c, err := kafka.NewConsumer(&cfg)

	if err != nil {
		return nil, err
	}

	consumerCtx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	log.Println("[KAFKA_CONSUMER] Registering Fx lifecycle hooks for consumer")
	p.Lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			p.Registry.mu.RLock()
			topics := make([]string, 0, len(p.Registry.handlers))
			for t := range p.Registry.handlers {
				topics = append(topics, t)
			}
			p.Registry.mu.RUnlock()

			if len(topics) == 0 {
				log.Println("[KAFKA_CONSUMER] no topics registered, skipping consumer start")
				return nil
			}

			fmt.Printf("[KAFKA_CONSUMER] listen on topic: %v\n", topics)
			if err := c.SubscribeTopics(topics, nil); err != nil {
				return err
			}

			fmt.Println("[KAFKA_CONSUMER] on start consumer")
			wg.Add(1)
			go func() {
				defer wg.Done()
				consumeLoop(consumerCtx, c, p.Registry, p.Checker, p.Inbox, groupID)
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Println("[KAFKA_CONSUMER] on stop consumer")
			cancel()

			closeCh := make(chan error, 1)
			go func() {
				closeCh <- c.Close()
			}()

			wgCh := make(chan struct{})
			go func() {
				wg.Wait()
				close(wgCh)
			}()

			var closeErr error
			for closeCh != nil || wgCh != nil {
				select {
				case err := <-closeCh:
					closeErr = err
					closeCh = nil
				case <-wgCh:
					wgCh = nil
				case <-ctx.Done():
					return ctx.Err()
				}
			}

			return closeErr
		},
	})

	return c, nil
}

func consumeLoop(ctx context.Context, c *kafka.Consumer, registry *HandlerRegistry, checker IdempotencyChecker, inboxStore *inbox.Store, groupID string) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		msg, err := c.ReadMessage(500)
		if err != nil {
			if kerr, ok := err.(kafka.Error); ok && kerr.Code() == kafka.ErrTimedOut {
				continue
			}
			log.Println("consumer error:", err)
			continue
		}

		topic := *msg.TopicPartition.Topic

		handler, ok := registry.Get(topic)
		if !ok {
			log.Println("no handler for topic:", topic)
			continue
		}

		headers := headersToMap(msg.Headers)
		eventID := headers["event_id"]
		eventType := headers["event_type"]
		consumerName := fmt.Sprintf("%s:%s", groupID, topic)

		var parsedEventID uuid.UUID
		var hasPersistentInbox bool
		if eventID != "" && inboxStore != nil {
			if id, parseErr := uuid.Parse(eventID); parseErr == nil {
				parsedEventID = id
				hasPersistentInbox = true
			} else {
				log.Printf("[KAFKA_CONSUMER] invalid event_id %q for topic %s: %v", eventID, topic, parseErr)
			}
		}

		if hasPersistentInbox {
			processed, checkErr := inboxStore.IsProcessed(ctx, parsedEventID, consumerName)
			if checkErr == nil && processed {
				log.Printf("[KAFKA_CONSUMER] Event %s already processed by %s. Skipping duplicate.", eventID, consumerName)
				_, commitErr := c.CommitMessage(msg)
				if commitErr != nil {
					log.Println("commit persistent duplicate skipped message failed:", commitErr)
				}
				continue
			}
			if checkErr != nil {
				log.Printf("[KAFKA_CONSUMER] WARNING: inbox processed check failed for event %s: %v", eventID, checkErr)
			}

			partitionID := int(msg.TopicPartition.Partition)
			offsetValue := int64(msg.TopicPartition.Offset)
			if err := inboxStore.MarkProcessing(ctx, inbox.MessageMetadata{
				EventID:      parsedEventID,
				ConsumerName: consumerName,
				Topic:        topic,
				PartitionID:  &partitionID,
				OffsetValue:  &offsetValue,
				EventType:    eventType,
				Payload:      msg.Value,
				Headers:      headers,
			}); err != nil {
				log.Printf("[KAFKA_CONSUMER] WARNING: inbox mark processing failed for event %s: %v", eventID, err)
			}
		}

		// Redis remains a fast idempotency cache; persistent inbox is checked first.
		for _, h := range msg.Headers {
			if h.Key == "event_id" {
				eventID = string(h.Value)
				break
			}
		}

		if eventID != "" && checker != nil {
			processed, checkErr := checker.IsProcessed(ctx, eventID)
			if checkErr == nil && processed {
				if hasPersistentInbox {
					if err := inboxStore.MarkProcessed(ctx, parsedEventID, consumerName); err != nil {
						log.Printf("[KAFKA_CONSUMER] WARNING: inbox mark processed for redis duplicate failed for event %s: %v", eventID, err)
					}
				}
				log.Printf("[KAFKA_CONSUMER] Event %s already processed. Skipping duplicate.", eventID)
				_, commitErr := c.CommitMessage(msg)
				if commitErr != nil {
					log.Println("commit duplicate skipped message failed:", commitErr)
				}
				continue
			}
		}

		err = handler(ctx, msg)
		if err != nil {
			log.Println("handler error:", err)
			if hasPersistentInbox {
				if markErr := inboxStore.MarkFailed(ctx, parsedEventID, consumerName, err); markErr != nil {
					log.Printf("[KAFKA_CONSUMER] WARNING: inbox mark failed failed for event %s: %v", eventID, markErr)
				}
			}
			continue
		}

		if hasPersistentInbox {
			if err := inboxStore.MarkProcessed(ctx, parsedEventID, consumerName); err != nil {
				log.Printf("[KAFKA_CONSUMER] WARNING: inbox mark processed failed for event %s: %v", eventID, err)
			}
		}

		// Mark processed in idempotency checker
		if eventID != "" && checker != nil {
			_ = checker.MarkProcessed(ctx, eventID, 24*time.Hour)
		}

		_, err = c.CommitMessage(msg)
		if err != nil {
			log.Println("commit failed:", err)
		}
	}
}

func headersToMap(headers []kafka.Header) map[string]string {
	out := make(map[string]string, len(headers))
	for _, h := range headers {
		out[h.Key] = string(h.Value)
	}
	return out
}
