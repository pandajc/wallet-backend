package logic

import (
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/zeromicro/go-zero/core/logc"
)

// TaskScheduler 定时任务调度器
type TaskScheduler struct {
	taskQueue chan func(context.Context) error
	buffSize  int
	cron      *cron.Cron
	task      func(context.Context) error
	taskName  string
}

// NewTaskScheduler 创建新的任务调度器
func NewTaskScheduler(ctx context.Context, interval time.Duration, maxWaitSize int,
	taskName string, task func(context.Context) error) *TaskScheduler {

	ts := &TaskScheduler{
		buffSize:  maxWaitSize,
		taskQueue: make(chan func(context.Context) error, maxWaitSize),
		cron:      cron.New(),
		task:      task,
		taskName:  taskName,
	}
	seconds := int(interval.Seconds())
	spec := fmt.Sprintf("@every %ds", seconds)
	entryID, err := ts.cron.AddFunc(spec, func() {
		ts.schedule(ctx, ts.task)
	})
	logc.Infof(ctx, "Cron job %s added with ID: %d, spec: %s", ts.taskName, entryID, spec)
	if err != nil {
		msg := fmt.Sprintf("Failed to add cron job %s, err: %v", ts.taskName, err)
		logc.Errorf(ctx, msg)
		panic(msg)
	}
	return ts
}

// schedule 调度任务执行
func (ts *TaskScheduler) schedule(ctx context.Context, task func(context.Context) error) error {
	// 尝试将任务加入队列
	select {
	case ts.taskQueue <- task:
		logc.Infof(ctx, "Task %s added to wait queue, current wait queue size: %d", ts.taskName, len(ts.taskQueue))
		return nil
	default:
		// 队列已满，拒绝任务
		logc.Infof(ctx, "Task %s wait queue is full, max size: %d", ts.taskName, ts.buffSize)
		return nil
	}
}

// StartTimerTask 启动定时任务
func (ts *TaskScheduler) StartTimerTask() {
	go ts.consume()
	ts.cron.Start()
}

// consume 处理任务队列中的任务
func (ts *TaskScheduler) consume() {
	for task := range ts.taskQueue {
		err := task(context.Background())
		if err != nil {
			logc.Errorf(context.Background(), "Task %s execution failed: %v", ts.taskName, err)
		}
	}
}

// Stop 关闭任务调度器
func (ts *TaskScheduler) Stop() {
	logc.Infof(context.Background(), "Task %s scheduler prepared to be closed", ts.taskName)
	ts.cron.Stop()
	close(ts.taskQueue)
	logc.Infof(context.Background(), "Task %s scheduler closed", ts.taskName)
}

// WaitingLength 获取当前等待队列大小
func (ts *TaskScheduler) WaitingLength() int {
	return len(ts.taskQueue)
}

// // WithTimeout 包装任务函数，添加超时控制
// func WithTimeout(task func(context.Context), timeout time.Duration) func(context.Context) {
// 	return func(ctx context.Context) {
// 		timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
// 		defer cancel()

// 		// 创建一个用于通知任务完成的channel
// 		done := make(chan struct{})

// 		// 在新的goroutine中执行任务
// 		go func() {
// 			task(timeoutCtx)
// 			close(done)
// 		}()

// 		// 等待任务完成或超时
// 		select {
// 		case <-done:
// 			// 任务正常完成
// 			return
// 		case <-timeoutCtx.Done():
// 			// 任务超时
// 			logc.Errorf(ctx, "Task execution timeout: %v", timeoutCtx.Err())
// 		}
// 	}
// }
