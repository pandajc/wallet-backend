package logic

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTaskScheduler(t *testing.T) {
	// 创建一个每秒执行一次的任务，任务内容是sleep 2秒，队列容量为2
	ctx := context.Background()
	interval := time.Second
	maxWaitSize := 2
	taskName := "test-task"

	var executedCount int
	task := func(ctx context.Context) error {
		time.Sleep(3 * time.Second)
		executedCount++
		return nil
	}

	ts := NewTaskScheduler(ctx, interval, maxWaitSize, taskName, task)
	assert.NotNil(t, ts)

	ts.StartTimerTask()

	time.Sleep(10 * time.Second)

	ts.Stop()
	fmt.Printf("Task %s executed %d times\n", taskName, executedCount)
	for i := 0; i < 5; i++ {
		fmt.Printf("Task %s queue size %d\n", taskName, ts.WaitingLength())
		time.Sleep(2 * time.Second)

	}

}
