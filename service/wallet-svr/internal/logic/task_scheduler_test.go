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

	ts, err := NewTaskScheduler(ctx, interval, maxWaitSize, taskName, task)
	assert.NoError(t, err)
	assert.NotNil(t, ts)

	// 启动定时任务
	ts.StartTimerTask()

	// 等待一段时间以观察任务执行情况
	time.Sleep(10 * time.Second)

	// 验证任务执行次数
	// 由于任务每秒触发一次但需要2秒完成，且队列容量为2，
	// 在5秒内应该只有2个任务被执行（队列满后新任务被拒绝）
	// assert.Equal(t, 2, executedCount)

	// 关闭任务调度器
	ts.Close()
	fmt.Printf("Task %s executed %d times\n", taskName, executedCount)
	for i := 0; i < 5; i++ {
		fmt.Printf("Task %s queue size %d\n", taskName, ts.Size())
		time.Sleep(2 * time.Second)

	}

}
