package queueadapter

import (
	"testing"
	"time"

	"github.com/dujiao-next/internal/queue"
	"github.com/hibiken/asynq"
)

type fakeQueueClient struct {
	submitOptions []asynq.Option
}

func (f *fakeQueueClient) EnqueueProcurementSubmit(_ queue.ProcurementSubmitPayload, options ...asynq.Option) error {
	f.submitOptions = options
	return nil
}

func (f *fakeQueueClient) EnqueueProcurementPollStatus(_ queue.ProcurementPollStatusPayload, _ time.Duration) error {
	return nil
}

func TestEnqueueSubmitPassesProcessInDelay(t *testing.T) {
	client := &fakeQueueClient{}
	if err := New(client).EnqueueSubmit(42, 5*time.Second); err != nil {
		t.Fatalf("EnqueueSubmit: %v", err)
	}

	for _, option := range client.submitOptions {
		if option.Type() != asynq.ProcessInOpt {
			continue
		}
		if option.Value() != 5*time.Second {
			t.Fatalf("ProcessIn = %v, want 5s", option.Value())
		}
		return
	}
	t.Fatal("EnqueueSubmit 未传递 asynq.ProcessIn 延迟")
}

func TestEnqueueSubmitWithoutDelayOmitsProcessIn(t *testing.T) {
	client := &fakeQueueClient{}
	if err := New(client).EnqueueSubmit(42, 0); err != nil {
		t.Fatalf("EnqueueSubmit: %v", err)
	}
	for _, option := range client.submitOptions {
		if option.Type() == asynq.ProcessInOpt {
			t.Fatalf("0 延迟不应传 ProcessIn: %v", option)
		}
	}
}
