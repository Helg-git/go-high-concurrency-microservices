package ch30

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// OrderEvent 订单事件
type OrderEvent struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

// KafkaProducer Kafka 生产者
func KafkaProducer() {
	// 创建 Writer，指定 Topic 和 Broker 地址
	w := &kafka.Writer{
		Addr:         kafka.TCP("localhost:9092"),
		Topic:        "order-events",
		Balancer:     &kafka.LeastBytes(), // 按消息大小分配 Partition
		BatchSize:    100,                   // 批量发送，提高吞吐
		BatchTimeout: 10 * time.Millisecond,
	}
	defer w.Close()

	event := OrderEvent{
		OrderID: "ORD-20260327001",
		UserID:  "U-10086",
		Amount:  29900,
		Status:  "created",
	}
	data, _ := json.Marshal(event)

	// 发送消息，Key 决定消息落到哪个 Partition
	err := w.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(event.OrderID),
		Value: data,
	})
	if err != nil {
		log.Printf("发送失败: %v", err)
	}
}

// ConsumeOrderEvents Kafka 消费者
func ConsumeOrderEvents() {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:9092"},
		Topic:    "order-events",
		GroupID:  "notification-service", // Consumer Group
		MinBytes: 1,                      // 最少拉取 1 字节
		MaxBytes: 1e6,                    // 最多拉取 1MB
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Printf("读取失败: %v", err)
			break
		}

		var event OrderEvent
		json.Unmarshal(msg.Value, &event)
		log.Printf("收到订单事件: %s, 状态: %s", event.OrderID, event.Status)
		// 处理业务逻辑...
	}
}

// ReliableConsume 可靠消费：手动提交 offset
func ReliableConsume(r *kafka.Reader) {
	for {
		msg, err := r.ReadMessage(context.Background())
		if err != nil {
			break
		}

		err = processOrder(msg.Value)
		if err != nil {
			// 处理失败，不提交 offset，下次重新消费
			log.Printf("处理失败: %v", err)
			continue
		}
		// 处理成功才提交 offset
		r.CommitMessages(context.Background(), msg)
	}
}

func processOrder(data []byte) error {
	// 处理订单逻辑
	return nil
}

// KafkaReliableProducer 可靠生产者：acks=all
func KafkaReliableProducer() {
	w := &kafka.Writer{
		Addr:         kafka.TCP("localhost:9092"),
		Topic:        "order-events",
		Balancer:     &kafka.LeastBytes(),
		RequiredAcks: kafka.RequireAll, // 所有 ISR 副本写入才算成功
	}
	defer w.Close()
	_ = w
}

// ConcurrentConsume 并发消费模式
func ConcurrentConsume(r *kafka.Reader, workers int) {
	msgCh := make(chan kafka.Message, 100)

	for i := 0; i < workers; i++ {
		go func() {
			for msg := range msgCh {
				processOrder(msg.Value)
			}
		}()
	}

	for {
		msg, err := r.ReadMessage(context.Background())
		if err != nil {
			break
		}
		msgCh <- msg
	}
	close(msgCh)
}
