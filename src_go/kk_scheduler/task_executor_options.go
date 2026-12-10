package kk_scheduler

import (
	"gitee.com/cruvie/kk_kit/go/kk_stage"

	gen "github.com/cruvie/kk_scheduler/src_go/gen/kk_scheduler"
)

// TaskExecutorOption configures TaskExecutor
type TaskExecutorOption func(*TaskExecutor)

// WithSchedulerClient sets the gRPC client for reporting
func WithSchedulerClient(client gen.KKScheduleClient) TaskExecutorOption {
	return func(t *TaskExecutor) {
		t.client = client
	}
}

func WithJobId(id string) TaskExecutorOption {
	return func(t *TaskExecutor) {
		t.jobId = id
	}
}

func WithStage(stage *kk_stage.Stage) TaskExecutorOption {
	return func(t *TaskExecutor) {
		t.stage = stage
	}
}
