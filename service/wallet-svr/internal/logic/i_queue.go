package logic

import "context"

type IQueue[T any] interface {
	Send(ctx context.Context, msg T) error
	Consume(ctx context.Context, consumeFunc func(context.Context, T) error)
}
