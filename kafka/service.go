package kafka

import (
	"context"
	"reflect"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/google/uuid"
)

type ProducerService struct {
	producer *kafka.Producer
}

func NewProducerService(p *kafka.Producer) *ProducerService {
	return &ProducerService{producer: p}
}

func (s *ProducerService) Publish(topic string, payload []byte) error {
	return s.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
	}, nil)
}

func (s *ProducerService) PublishWithHeaders(ctx context.Context, topic string, payload []byte, headers map[string]string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	kafkaHeaders := make([]kafka.Header, 0, len(headers))
	for k, v := range headers {
		kafkaHeaders = append(kafkaHeaders, kafka.Header{Key: k, Value: []byte(v)})
	}

	return s.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value:   payload,
		Headers: kafkaHeaders,
	}, nil)
}

func (s *ProducerService) PublishEvent(topic string, baseEvent interface{}, payload []byte) error {
	var headers []kafka.Header

	// Reflection or manual extraction of BaseEvent headers if it fits the schema
	if ev, ok := baseEvent.(interface {
		GetBaseEvent() interface{}
	}); ok {
		baseEvent = ev.GetBaseEvent()
	}

	// For simplicity, we can inspect or assert standard BaseEvent fields directly
	// or use json metadata. In our case, we can use reflection.
	// Since we know they all embed BaseEvent, we can do type assertions or write a helper.
	// Alternatively, we can use a reflection helper to get the fields of BaseEvent.

	type baseEventGetter interface {
		GetEventID() string
		GetEventType() string
		GetCorrelationID() string
	}

	// We'll write the reflection or direct headers mapping. Let's map it safely.
	// First let's serialize/deserialize or use json marshalling if we want to be safe,
	// but reflection is cleaner:
	var eventID, eventType, eventVersion, occurredAt, correlationID, causationID, sagaID, schoolID string

	// Let's use reflection to read fields: EventID, EventType, CorrelationID
	val := reflect.ValueOf(baseEvent)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Struct {
		// Try to find direct fields or inside embedded BaseEvent
		baseVal := val
		if !baseVal.FieldByName("EventID").IsValid() {
			if fBase := val.FieldByName("BaseEvent"); fBase.IsValid() {
				baseVal = fBase
			}
		}
		eventID = stringField(baseVal, "EventID")
		eventType = stringField(baseVal, "EventType")
		eventVersion = stringField(baseVal, "EventVersion")
		occurredAt = timeField(baseVal, "OccurredAt")
		correlationID = stringField(baseVal, "CorrelationID")
		causationID = stringField(baseVal, "CausationID")
		sagaID = stringField(baseVal, "SagaID")
		schoolID = uuidPtrField(baseVal, "SchoolID")
	}

	if eventID != "" {
		headers = append(headers, kafka.Header{Key: "event_id", Value: []byte(eventID)})
	}
	if eventType != "" {
		headers = append(headers, kafka.Header{Key: "event_type", Value: []byte(eventType)})
	}
	if eventVersion != "" {
		headers = append(headers, kafka.Header{Key: "event_version", Value: []byte(eventVersion)})
	}
	if occurredAt != "" {
		headers = append(headers, kafka.Header{Key: "occurred_at", Value: []byte(occurredAt)})
	}
	if correlationID != "" {
		headers = append(headers, kafka.Header{Key: "correlation_id", Value: []byte(correlationID)})
	}
	if causationID != "" {
		headers = append(headers, kafka.Header{Key: "causation_id", Value: []byte(causationID)})
	}
	if sagaID != "" {
		headers = append(headers, kafka.Header{Key: "saga_id", Value: []byte(sagaID)})
	}
	if schoolID != "" {
		headers = append(headers, kafka.Header{Key: "school_id", Value: []byte(schoolID)})
	}

	return s.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value:   payload,
		Headers: headers,
	}, nil)
}

func stringField(val reflect.Value, fieldName string) string {
	f := val.FieldByName(fieldName)
	if !f.IsValid() || f.Kind() != reflect.String {
		return ""
	}
	return f.String()
}

func timeField(val reflect.Value, fieldName string) string {
	f := val.FieldByName(fieldName)
	if !f.IsValid() {
		return ""
	}
	t, ok := f.Interface().(time.Time)
	if !ok || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func uuidPtrField(val reflect.Value, fieldName string) string {
	f := val.FieldByName(fieldName)
	if !f.IsValid() || f.Kind() != reflect.Ptr || f.IsNil() {
		return ""
	}
	id, ok := f.Interface().(*uuid.UUID)
	if !ok || id == nil || *id == uuid.Nil {
		return ""
	}
	return id.String()
}
