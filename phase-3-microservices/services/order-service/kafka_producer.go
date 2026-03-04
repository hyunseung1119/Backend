package main

// Kafka Producer 패턴 — 주문 서비스에서 이벤트 발행
//
// 학습 포인트:
// 1. at-least-once delivery: 기본 보장. consumer는 멱등 처리 필수
// 2. partition key: 같은 event_id의 메시지는 같은 파티션으로 → 순서 보장
// 3. 에러 핸들링: 발행 실패 시 재시도 + DLQ

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// OrderEvent represents an event published to Kafka.
type OrderEvent struct {
	EventType string    `json:"event_type"` // "ticket.reserved", "payment.completed", etc.
	OrderID   string    `json:"order_id"`
	EventID   string    `json:"event_id"`
	UserID    string    `json:"user_id"`
	SeatID    string    `json:"seat_id"`
	Amount    int       `json:"amount,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// KafkaProducer wraps kafka-go writer.
type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string, topic string) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.Hash{}, // partition key로 분배
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne, // leader ack (성능 vs 안전성 트레이드오프)
		MaxAttempts:  3,
	}

	return &KafkaProducer{writer: writer}
}

// Publish sends an event to Kafka.
// partitionKey ensures events for the same entity go to the same partition.
func (p *KafkaProducer) Publish(ctx context.Context, partitionKey string, event OrderEvent) error {
	event.Timestamp = time.Now()

	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(partitionKey),
		Value: value,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("publish to kafka: %w", err)
	}

	log.Printf("published event: %s (key=%s)", event.EventType, partitionKey)
	return nil
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

// 사용 예시:
//
//   producer := NewKafkaProducer([]string{"localhost:9092"}, "ticket.reserved")
//   defer producer.Close()
//
//   event := OrderEvent{
//       EventType: "ticket.reserved",
//       OrderID:   "order-uuid",
//       EventID:   "event-uuid",
//       UserID:    "user-uuid",
//       SeatID:    "seat-uuid",
//       Amount:    110000,
//   }
//
//   err := producer.Publish(ctx, event.EventID, event)
