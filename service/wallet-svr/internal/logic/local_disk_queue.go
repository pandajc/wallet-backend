package logic

import (
	"context"
	"os"
	"path"
	"reflect"

	"github.com/joncrlsn/dque"
	"github.com/zeromicro/go-zero/core/logc"
)

type LocalDiskQueue[T any] struct {
	dque *dque.DQue
}

const Q_DIR_PREFIX = "./data/dque"

func NewLocalDiskQueue[T any](qName string) (IQueue[T], error) {
	// 如果qdir不存在则新建文件夹（包括所有必要的父目录）
	if err := os.MkdirAll(Q_DIR_PREFIX, 0755); err != nil {
		return nil, err
	}
	// 仅在本地环境使用，设置为1方便调试
	segmentSize := 1

	// 构造函数：用于创建新对象以便 gob 解码
	newBuilder := func() interface{} {
		var t T
		tType := reflect.TypeOf(t)
		if tType.Kind() == reflect.Pointer {
			// T 是指针类型（如 *string），new 一个新的对象
			return reflect.New(tType.Elem()).Interface()
		}
		// T 是值类型（如 string），返回指针
		return new(T)
	}

	var q *dque.DQue
	var err error

	// 检查队列是否已存在
	qPath := path.Join(Q_DIR_PREFIX, qName)
	if _, statErr := os.Stat(qPath); os.IsNotExist(statErr) {
		// 队列不存在，创建新队列
		q, err = dque.New(qName, Q_DIR_PREFIX, segmentSize, newBuilder)
		if err != nil {
			return nil, err
		}
	} else {
		// 队列已存在，打开现有队列
		q, err = dque.Open(qName, Q_DIR_PREFIX, segmentSize, newBuilder)
		if err != nil {
			return nil, err
		}
	}

	return &LocalDiskQueue[T]{dque: q}, nil
}

func (q *LocalDiskQueue[T]) Send(ctx context.Context, msg T) error {
	return q.dque.Enqueue(msg)
}

func (q *LocalDiskQueue[T]) Consume(ctx context.Context, consumeFunc func(context.Context, T) error) {
	for {
		if iface, err := q.dque.DequeueBlock(); err != nil {
			logc.Errorf(ctx, "Error dequeuing item %v", err)
		} else {
			// 构造函数返回 T 类型的对象
			if msg, ok := iface.(T); ok {
				_ = consumeFunc(ctx, msg)
			} else {
				logc.Errorf(ctx, "Type assertion failed, expected T, got %T", iface)
			}
		}
	}
}
