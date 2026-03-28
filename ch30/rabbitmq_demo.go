package ch30

import (
	"context"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQProducer RabbitMQ 生产者
func RabbitMQProducer() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	// 声明 Topic 类型的 Exchange，durable=true 持久化
	err = ch.ExchangeDeclare(
		"order-exchange", "topic", true,
		false, false, false, nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	// 发送消息，routing key 决定路由
	err = ch.PublishWithContext(
		context.Background(),
		"order-exchange",
		"order.created",
		false, false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(`{"order_id":"ORD-001","user_id":"U-10086"}`),
		},
	)
	if err != nil {
		log.Printf("发送失败: %v", err)
	}
}

// RabbitMQConsumer RabbitMQ 消费者
func RabbitMQConsumer() {
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	// 声明持久化队列
	q, err := ch.QueueDeclare("sms-queue", true, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	// 绑定队列到 Exchange
	ch.QueueBind(q.Name, "order.created", "order-exchange", false, nil)

	// 注册消费者，auto-ack 设为 false
	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	for msg := range msgs {
		log.Printf("收到消息: %s", msg.Body)
		// 处理业务逻辑...
		msg.Ack(false) // 手动确认
	}
}

// RabbitMQReliablePublish 可靠发布：Exchange + Queue + 消息都持久化
func RabbitMQReliablePublish() {
	conn, _ := amqp.Dial("amqp://guest:guest@localhost:5672/")
	defer conn.Close()
	ch, _ := conn.Channel()

	// 1. Exchange 持久化
	ch.ExchangeDeclare("order-exchange", "topic", true, false, false, false, nil)

	// 2. Queue 持久化
	ch.QueueDeclare("sms-queue", true, false, false, false, nil)

	// 3. 消息持久化
	ch.PublishWithContext(context.Background(), "order-exchange", "order.created",
		false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent, // 写入磁盘
		ContentType:  "text/plain",
		Body:         []byte(`{"order_id":"ORD-001"}`),
	})
}

// RabbitMQDeadLetterQueue 死信队列配置
func RabbitMQDeadLetterQueue(ch *amqp.Channel) {
	// 声明业务队列，配置死信路由
	args := amqp.Table{
		"x-dead-letter-exchange":    "dlx-exchange",
		"x-dead-letter-routing-key": "sms-dead",
	}
	ch.QueueDeclare("sms-queue", true, false, false, false, args)
}

// RabbitMQDelayQueue 延迟消息
func RabbitMQDelayQueue(ch *amqp.Channel) {
	// 声明延迟队列，消息过期后转入死信队列
	args := amqp.Table{
		"x-dead-letter-exchange":    "order-exchange",
		"x-dead-letter-routing-key": "order.timeout",
	}
	ch.QueueDeclare("order-delay-queue", true, false, false, false, args)

	// 发送时设置过期时间（毫秒）
	ch.PublishWithContext(context.Background(), "order-delay-exchange", "order.delay",
		false, false, amqp.Publishing{
		Expiration: "1800000", // 30 分钟
		Body:       []byte("order-id-001"),
	})
}
