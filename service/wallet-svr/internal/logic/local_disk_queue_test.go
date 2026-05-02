package logic_test

import (
	"context"
	"fmt"
	"testing"
	"time"
	"wallet-backend/service/wallet-svr/internal/logic"
)

func TestLocalDiskQueue_Send(t *testing.T) {

	q, err := logic.NewLocalDiskQueue[*string]("test-queue")
	if err != nil {
		t.Fatalf("NewLocalDiskQueue() failed: %v", err)
	}
	go func() {
		q.Consume(context.Background(), func(ctx context.Context, msg *string) error {
			if err != nil {
				t.Errorf("Consume() failed: %v", err)
			} else {
				t.Logf("Consume msg: %v", msg)
			}
			return nil
		})
	}()
	for i := range 10 {
		str := fmt.Sprintf("test mssssssg ===== %d", i)
		if err := q.Send(context.Background(), &str); err != nil {
			t.Fatalf("Send() failed: %v", err)
		} else {
			t.Logf("Send() success: %v", i)
		}
	}

	time.Sleep(time.Millisecond * time.Duration(5000))
	t.Logf("TestLocalDiskQueue_Send() passed")
}
