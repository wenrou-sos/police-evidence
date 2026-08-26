package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func TestCollectionWorkflow(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, err := env.createOfficer(ctx, "100001", "张民警", domain.ClassSecret)
	if err != nil {
		t.Fatal(err)
	}
	reviewer, err := env.createOfficer(ctx, "100002", "李审核", domain.ClassTopSecret)
	if err != nil {
		t.Fatal(err)
	}
	caseRecord, err := env.createCase(ctx, officer.ID)
	if err != nil {
		t.Fatal(err)
	}

	task, err := env.collection.CreateTask(ctx, service.TaskInput{
		CaseID:     caseRecord.ID,
		Target:     "涉案手机",
		AssigneeID: officer.ID,
		Deadline:   start.Add(48 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.collection.StartTask(ctx, task.ID); err != nil {
		t.Fatal(err)
	}

	evidence, err := env.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID:         caseRecord.ID,
		TaskID:         task.ID,
		Type:           domain.TypeElectronic,
		Description:    "聊天记录截图",
		Source:         "手机提取",
		Classification: domain.ClassSecret,
		CollectedBy:    officer.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusPending {
		t.Fatalf("登记后状态应为 pending，得到 %s", evidence.Status)
	}

	evidence, err = env.collection.CollectContent(ctx, evidence.ID, officer.ID, "原始聊天记录内容")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusSubmitted || evidence.ContentHash == "" {
		t.Fatalf("采集后状态应为 submitted 且含哈希，得到 %s", evidence.Status)
	}

	evidence, err = env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusReviewing {
		t.Fatalf("提交后状态应为 reviewing，得到 %s", evidence.Status)
	}

	evidence, err = env.collection.ReviewEvidence(ctx, evidence.ID, reviewer.ID, true, "来源合法")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusActive {
		t.Fatalf("审核通过后状态应为 active，得到 %s", evidence.Status)
	}

	taskAfter, err := env.collection.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if taskAfter.Status != domain.TaskCompleted {
		t.Fatalf("审核通过后任务应完成，得到 %s", taskAfter.Status)
	}
}

func TestReviewRejectThenResubmit(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, _ := env.createOfficer(ctx, "200001", "王民警", domain.ClassInternal)
	reviewer, _ := env.createOfficer(ctx, "200002", "赵审核", domain.ClassConfidential)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, _ := env.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID:         caseRecord.ID,
		Type:           domain.TypeDocument,
		Description:    "合同文件",
		Classification: domain.ClassInternal,
		CollectedBy:    officer.ID,
	})
	_, _ = env.collection.CollectContent(ctx, evidence.ID, officer.ID, "合同内容")
	_, err := env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	evidence, err = env.collection.ReviewEvidence(ctx, evidence.ID, reviewer.ID, false, "来源不清")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusRejected {
		t.Fatalf("驳回后状态应为 rejected，得到 %s", evidence.Status)
	}

	evidence, err = env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Status != domain.StatusReviewing {
		t.Fatalf("重新提交后状态应为 reviewing，得到 %s", evidence.Status)
	}
}

func TestInvalidStateTransitionRejected(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()
	officer, _ := env.createOfficer(ctx, "300001", "孙民警", domain.ClassPublic)
	caseRecord, _ := env.createCase(ctx, officer.ID)
	evidence, _ := env.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID:         caseRecord.ID,
		Type:           domain.TypePhysical,
		Description:    "物证",
		Classification: domain.ClassPublic,
		CollectedBy:    officer.ID,
	})

	if _, err := env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID); err == nil {
		t.Fatal("pending 状态直接提交应报错")
	} else if !errors.Is(err, service.ErrInvalidState) {
		t.Fatalf("期望非法状态错误，得到 %v", err)
	}
}
