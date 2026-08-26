package service_test

import (
	"context"
	"testing"
	"time"

	"evidence/internal/domain"
	"evidence/internal/service"
)

func TestReviewRejectionReopensCollectionTask(t *testing.T) {
	start := time.Date(2026, 8, 25, 10, 0, 0, 0, time.UTC)
	env := newTestEnv(start)
	ctx := context.Background()

	officer, err := env.createOfficer(ctx, "700001", "采集民警", domain.ClassSecret)
	if err != nil {
		t.Fatal(err)
	}
	reviewer, err := env.createOfficer(ctx, "700002", "审核人员", domain.ClassTopSecret)
	if err != nil {
		t.Fatal(err)
	}
	caseRecord, err := env.createCase(ctx, officer.ID)
	if err != nil {
		t.Fatal(err)
	}
	deadline := start.Add(48 * time.Hour)
	task, err := env.collection.CreateTask(ctx, service.TaskInput{
		CaseID: caseRecord.ID, Target: "待采集设备", AssigneeID: officer.ID, Deadline: deadline,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.collection.StartTask(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	evidence, err := env.collection.RegisterEvidence(ctx, service.RegisterEvidenceInput{
		CaseID: caseRecord.ID, TaskID: task.ID, Type: domain.TypeElectronic,
		Description: "待审核证据", Classification: domain.ClassSecret, CollectedBy: officer.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.collection.CollectContent(ctx, evidence.ID, officer.ID, "原始内容"); err != nil {
		t.Fatal(err)
	}
	if _, err := env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.collection.ReviewEvidence(ctx, evidence.ID, reviewer.ID, false, "内容不足"); err != nil {
		t.Fatal(err)
	}

	updatedTask, err := env.collection.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedTask.Status != domain.TaskInProgress {
		t.Fatalf("审核驳回后任务应回到 in_progress，得到 %s", updatedTask.Status)
	}
	if updatedTask.AssigneeID != officer.ID || !updatedTask.Deadline.Equal(deadline) {
		t.Fatalf("审核驳回不应清除任务负责人和截止时间，得到 assignee=%q deadline=%s", updatedTask.AssigneeID, updatedTask.Deadline)
	}

	if _, err := env.collection.SubmitEvidence(ctx, evidence.ID, officer.ID); err != nil {
		t.Fatalf("任务重新开放后证据应可再次提交审核，得到 %v", err)
	}
}
