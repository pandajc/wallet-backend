package logic

import (
	"context"
)

// LocalQueue 泛型队列实现
type LocalQueue[T any] struct {
	messages chan T
}

// NewLocalQueue 创建新的队列实例
func NewLocalQueue[T any](bufferSize int) IQueue[T] {
	return &LocalQueue[T]{
		messages: make(chan T, bufferSize),
	}
}

// Send 发送消息到队列
func (q *LocalQueue[T]) Send(ctx context.Context, msg T) error {
	select {
	case q.messages <- msg:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Consume 消费队列中的消息
func (q *LocalQueue[T]) Consume(ctx context.Context, consumeFunc func(context.Context, T) error) {
	for {
		select {
		case msg := <-q.messages:
			// 如果设置了消费者处理函数，则调用它处理消息
			if consumeFunc != nil {
				// 直接在当前goroutine中处理消息，确保顺序处理
				_ = consumeFunc(ctx, msg)
			}
		case <-ctx.Done():
			// 上下文取消时，继续处理完通道中剩余的消息
			for {
				select {
				case msg := <-q.messages:
					if consumeFunc != nil {
						_ = consumeFunc(ctx, msg)
					}
				default:
					// 没有更多消息时关闭通道并返回
					close(q.messages)
					return
				}
			}
		}
	}
}

/*
使用示例：

import (
	"context"
	"fmt"
)

// 定义消息类型
type Message struct {
	Content string
}

// 定义消费者处理函数
func processMessage(ctx context.Context, msg Message) error {
	fmt.Printf("处理消息: %s\n", msg.Content)
	return nil
}

// 创建队列实例
queue := NewLocalQueue[Message](10)

// 启动消费者goroutine
ctx, cancel := context.WithCancel(context.Background())
go queue.Consume(ctx, processMessage)

defer func() {
	cancel()
}()

// 发送消息
err := queue.Send(ctx, Message{Content: "Hello, World!"})
if err != nil {
	fmt.Printf("发送消息失败: %v\n", err)
}
*/
