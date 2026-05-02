package logic

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/google/uuid"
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

func TestBloomFilter(t *testing.T) {
	// 创建布隆过滤器：100000个元素，1%误判率
	filter := bloom.NewWithEstimates(10000, 0.1)

	// 生成10000个UUID并添加到布隆过滤器
	fmt.Println("=== 添加10000个UUID到布隆过滤器 ===")
	uuids := make([]string, 10000)
	for i := 0; i < 10000; i++ {
		uuids[i] = uuid.New().String()
		filter.AddString(uuids[i])
	}
	fmt.Printf("已添加 %d 个UUID\n\n", len(uuids))

	// 测试1：检查已添加的UUID（应该都是true）
	fmt.Println("=== 测试已添加的UUID（应该都是true，不打印） ===")
	falsePositiveCount := 0
	for _, id := range uuids {
		if !filter.Test([]byte(id)) {
			fmt.Printf("❌ 误判：已添加的UUID返回false - %s\n", id)
			falsePositiveCount++
		}
	}

	// 测试2：检查新的UUID（应该大部分是false）
	fmt.Println("\n=== 测试新的UUID（打印false的结果） ===")
	trueNegativeCount := 0
	falseNegativeCount := 0
	for i := 0; i < 10000; i++ {
		newUUID := uuid.New().String()
		if !filter.Test([]byte(newUUID)) {
			fmt.Printf("✓ false（正确）: %s\n", newUUID)
			trueNegativeCount++
		} else {
			// true的情况不打印（误判）
			falseNegativeCount++
		}
	}

	fmt.Printf("\n=== 统计结果 ===\n")
	fmt.Printf("已添加UUID测试：%d个中%d个返回true，%d个返回false\n", len(uuids), len(uuids)-falsePositiveCount, falsePositiveCount)
	fmt.Printf("新UUID测试：10000个中%d个返回false（正确），%d个返回true（误判，%.2f%%误判率）\n",
		trueNegativeCount, falseNegativeCount, float64(falseNegativeCount)/100)

	// 验证误判率是否在合理范围内
	if falseNegativeCount > 150 { // 1%误判率，10000个样本中超过150个算异常
		t.Errorf("误判率过高：%.2f%%", float64(falseNegativeCount)/100)
	}
}
