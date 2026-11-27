package order

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type checkoutRepo struct {
	fakeRepo
	status string
	total  int64
	steps  []string
}

func (r *checkoutRepo) GetOrder(context.Context, string, string, string) (*model.OrderDetail, error) {
	return &model.OrderDetail{ID: "order-1", OrderNo: "O1", Status: r.status, TotalAmount: r.total, Items: []model.OrderLine{}}, nil
}

func (r *checkoutRepo) TransitionOrder(_ context.Context, command model.OrderTransitionCommand) (model.OrderTransitionResult, error) {
	r.steps = append(r.steps, command.ToStatus)
	r.status = command.ToStatus
	return model.OrderTransitionResult{OrderID: command.OrderID, ToStatus: command.ToStatus}, nil
}

type recordingPayer struct {
	calls       int
	statusAtPay string
	repo        *checkoutRepo
	amount      int64
}

func (p *recordingPayer) PayCash(_ context.Context, _ Actor, _ string, in CashPayInput) (model.CashPaymentResult, error) {
	p.calls++
	p.statusAtPay = p.repo.status
	p.amount = in.Amount
	return model.CashPaymentResult{Payment: model.CashPaymentTransaction{ID: "pay-1", OrderID: in.OrderID, Amount: in.Amount, ReceivedAmount: in.ReceivedAmount, ChangeAmount: in.ReceivedAmount - in.Amount, Status: "succeeded"}}, nil
}

func checkoutService(t *testing.T, repo *checkoutRepo) *Service {
	t.Helper()
	auth := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionRead, PermissionConfirm, PermissionComplete}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestCheckoutTablePaysOnceThenCompletes(t *testing.T) {
	repo := &checkoutRepo{status: model.OrderStatusConfirmed, total: 1800}
	payer := &recordingPayer{repo: repo}
	result, err := checkoutService(t, repo).CheckoutTable(context.Background(), testActor(), "store-1", "checkout-1", CheckoutTableInput{OrderType: model.OrderTypeTakeaway, SessionID: "session-1", ActiveOrderID: "order-1", ShiftID: "shift-1", ReceivedAmount: 2000, Pay: true}, payer)
	if err != nil {
		t.Fatal(err)
	}
	if payer.calls != 1 || payer.statusAtPay != model.OrderStatusConfirmed || payer.amount != 1800 {
		t.Fatalf("收款=%d 状态=%s 金额=%d", payer.calls, payer.statusAtPay, payer.amount)
	}
	want := []string{model.OrderStatusPreparing, model.OrderStatusReady, model.OrderStatusCompleted}
	if len(repo.steps) != len(want) {
		t.Fatalf("状态流转=%v", repo.steps)
	}
	for i := range want {
		if repo.steps[i] != want[i] {
			t.Fatalf("状态流转=%v", repo.steps)
		}
	}
	if result.Order.Status != model.OrderStatusCompleted || result.Payment.ChangeAmount != 200 {
		t.Fatalf("结果=%+v", result)
	}
}

func TestCheckoutTableReplaySkipsStatusWalk(t *testing.T) {
	repo := &checkoutRepo{status: model.OrderStatusCompleted, total: 1800}
	payer := &recordingPayer{repo: repo}
	result, err := checkoutService(t, repo).CheckoutTable(context.Background(), testActor(), "store-1", "checkout-1", CheckoutTableInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", ActiveOrderID: "order-1", ShiftID: "shift-1", ReceivedAmount: 2000, Pay: true}, payer)
	if err != nil {
		t.Fatal(err)
	}
	if payer.calls != 1 || len(repo.steps) != 0 || result.Order.Status != model.OrderStatusCompleted || result.Payment.ID != "pay-1" {
		t.Fatalf("收款=%d 流转=%v 结果=%+v", payer.calls, repo.steps, result)
	}
}

func TestCheckoutTableConfirmsDraftBeforePayment(t *testing.T) {
	repo := &checkoutRepo{status: model.OrderStatusDraft, total: 1800}
	payer := &recordingPayer{repo: repo}
	_, err := checkoutService(t, repo).CheckoutTable(context.Background(), testActor(), "store-1", "checkout-1", CheckoutTableInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", ActiveOrderID: "order-1", ShiftID: "shift-1", ReceivedAmount: 1800, Pay: true}, payer)
	if err != nil {
		t.Fatal(err)
	}
	if payer.statusAtPay != model.OrderStatusConfirmed || repo.steps[0] != model.OrderStatusConfirmed || repo.status != model.OrderStatusCompleted {
		t.Fatalf("收款时状态=%s 流转=%v", payer.statusAtPay, repo.steps)
	}
}

func TestCheckoutTableRejectsShortPaymentBeforeCharging(t *testing.T) {
	repo := &checkoutRepo{status: model.OrderStatusConfirmed, total: 1800}
	payer := &recordingPayer{repo: repo}
	_, err := checkoutService(t, repo).CheckoutTable(context.Background(), testActor(), "store-1", "checkout-1", CheckoutTableInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", ActiveOrderID: "order-1", ShiftID: "shift-1", ReceivedAmount: 100, Pay: true}, payer)
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || payer.calls != 0 {
		t.Fatalf("错误=%v 收款=%d", err, payer.calls)
	}
}
