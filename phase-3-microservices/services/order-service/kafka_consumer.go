package main

// Kafka Consumer 패턴 — 결제 서비스에서 이벤트 소비
//
// 학습 포인트:
// 1. Consumer Group: 같은 그룹의 consumer들이 파티션을 나눠 가짐
// 2. 멱등 처리: 같은 메시지가 2번 올 수 있음 → idempotency_key 체크
// 3. DLQ: 처리 실패 메시지는 Dead Letter Queue로 보내서 나중에 재처리
// 4. Graceful shutdown: context 취소로 안전하게 종료

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

// KafkaConsumer wraps kafka-go reader with consumer group.
type KafkaConsumer struct {
	reader  *kafka.Reader
	handler MessageHandler
}

// MessageHandler processes a single Kafka message.
// Return error to trigger retry/DLQ.
type MessageHandler func(ctx context.Context, event OrderEvent) error

func NewKafkaConsumer(brokers []string, topic, groupID string, handler MessageHandler) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 1,
		MaxBytes: 10e6, // 10MB
	})

	return &KafkaConsumer{
		reader:  reader,
		handler: handler,
	}
}

// Start begins consuming messages. Blocks until context is cancelled.
func (c *KafkaConsumer) Start(ctx context.Context) error {
	log.Printf("kafka consumer started (topic=%s)", c.reader.Config().Topic)

	for {
		// context가 취소되면 루프 종료 (graceful shutdown)
		select {
		case <-ctx.Done():
			log.Println("kafka consumer shutting down...")
			return c.reader.Close()
		default:
		}

		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil // context cancelled
			}
			log.Printf("ERROR reading kafka message: %v", err)
			continue
		}

		var event OrderEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("ERROR unmarshaling message: %v (sending to DLQ)", err)
			// TODO: DLQ로 전송
			continue
		}

		if err := c.handler(ctx, event); err != nil {
			log.Printf("ERROR handling event %s: %v (sending to DLQ)", event.EventType, err)
			// TODO: DLQ로 전송
			continue
		}

		log.Printf("processed event: %s (order=%s)", event.EventType, event.OrderID)
	}
}

// 사용 예시:
//
//   handler := func(ctx context.Context, event OrderEvent) error {
//       switch event.EventType {
//       case "ticket.reserved":
//           return processPayment(ctx, event)
//       case "payment.completed":
//           return confirmSeat(ctx, event)
//       default:
//           return fmt.Errorf("unknown event type: %s", event.EventType)
//       }
//   }
//
//   consumer := NewKafkaConsumer(
//       []string{"localhost:9092"},
//       "ticket.reserved",
//       "payment-service-group",
//       handler,
//   )
//
//   ctx, cancel := context.WithCancel(context.Background())
//   defer cancel()
//   consumer.Start(ctx)

// idempotentHandler wraps a handler with idempotency check.
// 같은 order_id + event_type 조합은 한 번만 처리.
func idempotentHandler(inner MessageHandler) MessageHandler {
	// 실제 구현에서는 Redis나 DB로 체크
	processed := make(map[string]bool)

	return func(ctx context.Context, event OrderEvent) error {
		key := fmt.Sprintf("%s:%s", event.OrderID, event.EventType)
		if processed[key] {
			log.Printf("skipping duplicate event: %s", key)
			return nil
		}

		if err := inner(ctx, event); err != nil {
			return err
		}

		processed[key] = true
		return nil
	}
}
