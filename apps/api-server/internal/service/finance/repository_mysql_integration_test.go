package finance

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

func TestMySQLFinanceRepositoryVerticalSlice(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.CashDrawers.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}
	tenantID, storeID, foreignStoreID, userID, otherUserID := ulid.Make().String(), ulid.Make().String(), ulid.Make().String(), ulid.Make().String(), ulid.Make().String()
	t.Cleanup(func() {
		_, _ = dao.IdempotencyRequests.Ctx(ctx).Where(do.IdempotencyRequests{TenantId: tenantID}).Delete()
		_, _ = dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID}).Delete()
		_, _ = dao.CashMovements.Ctx(ctx).Where(do.CashMovements{TenantId: tenantID}).Delete()
		_, _ = dao.RefundTransactions.Ctx(ctx).Where(do.RefundTransactions{TenantId: tenantID}).Delete()
		_, _ = dao.Refunds.Ctx(ctx).Where(do.Refunds{TenantId: tenantID}).Delete()
		_, _ = dao.PaymentTransactions.Ctx(ctx).Where(do.PaymentTransactions{TenantId: tenantID}).Delete()
		_, _ = dao.PaymentAttempts.Ctx(ctx).Where(do.PaymentAttempts{TenantId: tenantID}).Delete()
		_, _ = dao.PaymentIntents.Ctx(ctx).Where(do.PaymentIntents{TenantId: tenantID}).Delete()
		_, _ = dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID}).Delete()
		_, _ = dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID}).Delete()
		_, _ = dao.Shifts.Ctx(ctx).Where(do.Shifts{TenantId: tenantID}).Delete()
		_, _ = dao.CashDrawers.Ctx(ctx).Where(do.CashDrawers{TenantId: tenantID}).Delete()
		_, _ = dao.Users.Ctx(ctx).Where(do.Users{TenantId: tenantID}).Delete()
		_, _ = dao.Stores.Ctx(ctx).Where(do.Stores{TenantId: tenantID}).Delete()
		_, _ = dao.Tenants.Ctx(ctx).Where(do.Tenants{Id: tenantID}).Delete()
	})
	mustFinance(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenantID, Code: "fin-" + tenantID, Name: "Finance", Status: 1}).Insert())
	mustFinance(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: storeID, TenantId: tenantID, Code: "S1", Name: "Store", Status: 1}).Insert())
	mustFinance(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: foreignStoreID, TenantId: tenantID, Code: "S2", Name: "Other", Status: 1}).Insert())
	hash, err := identity.HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	mustFinance(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: userID, TenantId: tenantID, Username: "cashier", DisplayName: "Cashier", PasswordHash: hash, Status: 1, TokenVersion: 1}).Insert())
	mustFinance(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: otherUserID, TenantId: tenantID, Username: "other-cashier", DisplayName: "Other Cashier", PasswordHash: hash, Status: 1, TokenVersion: 1}).Insert())
	repository := NewMySQLRepository()
	drawer := model.CashDrawer{ID: ulid.Make().String(), TenantID: tenantID, StoreID: storeID, Code: "D1", Name: "Counter", Status: model.CashDrawerActive}
	if err = repository.CreateDrawer(ctx, drawer, userID, "drawer-create"); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateDrawer(ctx, model.CashDrawer{ID: ulid.Make().String(), TenantID: tenantID, StoreID: storeID, Code: "D1", Name: "Duplicate", Status: 1}, userID, "drawer-duplicate"); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate drawer: %v", err)
	}
	foreign, err := repository.ListDrawers(ctx, tenantID, foreignStoreID)
	if err != nil || len(foreign) != 0 {
		t.Fatalf("store isolation: %#v %v", foreign, err)
	}
	now := time.Now().UTC()
	makeShift := func() model.Shift {
		id := ulid.Make().String()
		return model.Shift{ID: id, TenantID: tenantID, StoreID: storeID, DrawerID: drawer.ID, ShiftNo: "S-" + id, Status: model.ShiftStatusOpen, OpenedBy: userID, OpenedAt: now, OpeningFloatAmount: 1000}
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	shifts := []model.Shift{makeShift(), makeShift()}
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = repository.OpenShift(context.Background(), shifts[i], "open-"+shifts[i].ID)
		}(i)
	}
	wg.Wait()
	var opened model.Shift
	success, conflict := 0, 0
	for i, openErr := range errs {
		if openErr == nil {
			success++
			opened = shifts[i]
		} else if gerror.Code(openErr).Code() == consts.CodeConflict.Code() {
			conflict++
		} else {
			t.Fatalf("concurrent open: %v", openErr)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("open outcomes success=%d conflict=%d", success, conflict)
	}

	publicationID, orderID := ulid.Make().String(), ulid.Make().String()
	mustFinance(t)(dao.StoreMenuPublications.Ctx(ctx).Data(do.StoreMenuPublications{Id: publicationID, TenantId: tenantID, StoreId: storeID, Version: 1, IdempotencyKey: "finance-" + publicationID, Snapshot: `{}`, SnapshotSha256: strings.Repeat("a", 64), PublishedBy: userID}).Insert())
	mustFinance(t)(dao.Orders.Ctx(ctx).Data(do.Orders{Id: orderID, TenantId: tenantID, StoreId: storeID, OrderNo: "O-" + orderID, OrderType: "quick_sale", FulfillmentType: "takeaway", MenuPublicationId: publicationID, Status: "confirmed", Held: 0, GuestCount: 1, SubtotalAmount: 1000, DiscountAmount: 0, ServiceChargeAmount: 0, TaxAmount: 0, RoundingAmount: 0, TotalAmount: 1000, Note: "", CreatedBy: userID, ConfirmedAt: gtime.New(now)}).Insert())
	paymentCommand := func(requestID, hash string, amount, received int64) model.CashPaymentCommand {
		return model.CashPaymentCommand{TenantID: tenantID, StoreID: storeID, OrderID: orderID, ShiftID: opened.ID, IntentID: ulid.Make().String(), AttemptID: ulid.Make().String(), TransactionID: ulid.Make().String(), MovementID: ulid.Make().String(), ActorID: userID, RequestID: requestID, RequestSHA256: hash, Amount: amount, ReceivedAmount: received, PaidAt: now}
	}
	wrongCashier := paymentCommand("pay-wrong-cashier", strings.Repeat("0", 64), 1, 1)
	wrongCashier.ActorID = otherUserID
	if _, err = repository.CreateCashPayment(ctx, wrongCashier); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("payment on another cashier's shift: %v", err)
	}
	if count, countErr := dao.PaymentIntents.Ctx(ctx).Where(do.PaymentIntents{TenantId: tenantID, StoreId: storeID, Id: wrongCashier.IntentID}).Count(); countErr != nil || count != 0 {
		t.Fatalf("wrong-cashier payment must roll back intent count=%d err=%v", count, countErr)
	}

	firstCommand := paymentCommand("pay-first", strings.Repeat("1", 64), 600, 1000)
	first, err := repository.CreateCashPayment(ctx, firstCommand)
	if err != nil || first.Idempotent || first.Payment.Amount != 600 || first.Payment.ChangeAmount != 400 {
		t.Fatalf("first payment=%#v err=%v", first, err)
	}
	replayCommand := paymentCommand("pay-first", strings.Repeat("1", 64), 600, 1000)
	replay, err := repository.CreateCashPayment(ctx, replayCommand)
	if err != nil || !replay.Idempotent || replay.Payment.ID != first.Payment.ID {
		t.Fatalf("payment replay=%#v err=%v", replay, err)
	}
	conflictCommand := paymentCommand("pay-first", strings.Repeat("2", 64), 600, 1000)
	if _, err = repository.CreateCashPayment(ctx, conflictCommand); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("payment hash conflict: %v", err)
	}

	paymentErrs := make([]error, 2)
	payments := make([]model.CashPaymentResult, 2)
	paymentCommands := []model.CashPaymentCommand{
		paymentCommand("pay-concurrent-1", strings.Repeat("3", 64), 400, 500),
		paymentCommand("pay-concurrent-2", strings.Repeat("4", 64), 400, 500),
	}
	wg = sync.WaitGroup{}
	for i := range paymentCommands {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payments[i], paymentErrs[i] = repository.CreateCashPayment(context.Background(), paymentCommands[i])
		}(i)
	}
	wg.Wait()
	paymentSuccess, paymentConflict := 0, 0
	for i := range paymentErrs {
		if paymentErrs[i] == nil {
			paymentSuccess++
		} else if gerror.Code(paymentErrs[i]).Code() == consts.CodeConflict.Code() {
			paymentConflict++
		} else {
			t.Fatalf("concurrent payment %d: %#v %v", i, payments[i], paymentErrs[i])
		}
	}
	if paymentSuccess != 1 || paymentConflict != 1 {
		t.Fatalf("payment outcomes success=%d conflict=%d errors=%v", paymentSuccess, paymentConflict, paymentErrs)
	}
	var cashSale struct{ Amount int64 }
	if err = dao.CashMovements.Ctx(ctx).Fields("amount").Where(do.CashMovements{TenantId: tenantID, StoreId: storeID, PaymentTransactionId: first.Payment.ID}).Scan(&cashSale); err != nil || cashSale.Amount != 600 {
		t.Fatalf("cash sale must use due amount: %#v %v", cashSale, err)
	}
	var firstMovement struct {
		SequenceNo uint64 `orm:"sequence_no"`
		RequestID  string `orm:"request_id"`
	}
	if err = dao.CashMovements.Ctx(ctx).Fields("sequence_no,request_id").Where(do.CashMovements{TenantId: tenantID, StoreId: storeID, PaymentTransactionId: first.Payment.ID}).Scan(&firstMovement); err != nil || firstMovement.SequenceNo != 2 || firstMovement.RequestID != firstCommand.RequestID {
		t.Fatalf("cash sale sequence/request=%#v err=%v", firstMovement, err)
	}
	var paymentAudit struct {
		Action, ResourceType, ResourceID, RequestID string
	}
	if err = dao.AuditEvents.Ctx(ctx).Fields("action,resource_type,resource_id,request_id").Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID, Action: "payment.cash.succeeded", ResourceId: first.Payment.ID}).Scan(&paymentAudit); err != nil || paymentAudit.ResourceType != "payment_transaction" || paymentAudit.RequestID != firstCommand.RequestID {
		t.Fatalf("payment audit=%#v err=%v", paymentAudit, err)
	}

	refundRequest := func(requestID, hash string, amount int64) model.CashRefundCommand {
		return model.CashRefundCommand{TenantID: tenantID, StoreID: storeID, OrderID: orderID, PaymentTransactionID: first.Payment.ID, RefundID: ulid.Make().String(), ActorID: userID, RequestID: requestID, RequestSHA256: hash, Amount: amount, Reason: "customer return", At: now.Add(10 * time.Minute)}
	}
	decide := func(refundID, requestID, hash string, approve bool) model.CashRefundDecisionCommand {
		return model.CashRefundDecisionCommand{TenantID: tenantID, StoreID: storeID, RefundID: refundID, ActorID: userID, RequestID: requestID, RequestSHA256: hash, Approve: approve, RejectionReason: "declined", At: now.Add(20 * time.Minute)}
	}
	complete := func(refundID, requestID, hash, actorID string) model.CashRefundCommand {
		return model.CashRefundCommand{TenantID: tenantID, StoreID: storeID, RefundID: refundID, ShiftID: opened.ID, TransactionID: ulid.Make().String(), MovementID: ulid.Make().String(), ActorID: actorID, RequestID: requestID, RequestSHA256: hash, At: now.Add(30 * time.Minute)}
	}
	requestCommand := refundRequest("refund-request", strings.Repeat("a", 64), 400)
	requested, err := repository.RequestCashRefund(ctx, requestCommand)
	if err != nil || requested.Idempotent || requested.Refund.Status != model.RefundStatusPending || requested.Refund.RequestedAmount != 400 {
		t.Fatalf("request refund=%#v err=%v", requested, err)
	}
	replayRequest := requestCommand
	replayRequest.RefundID = ulid.Make().String()
	replayedRequest, err := repository.RequestCashRefund(ctx, replayRequest)
	if err != nil || !replayedRequest.Idempotent || replayedRequest.Refund.ID != requested.Refund.ID {
		t.Fatalf("request replay=%#v err=%v", replayedRequest, err)
	}
	conflictingRequest := refundRequest("refund-request", strings.Repeat("b", 64), 400)
	if _, err = repository.RequestCashRefund(ctx, conflictingRequest); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("refund request hash conflict: %v", err)
	}
	approved, err := repository.DecideCashRefund(ctx, decide(requested.Refund.ID, "refund-approve", strings.Repeat("c", 64), true))
	if err != nil || approved.Refund.Status != model.RefundStatusApproved {
		t.Fatalf("approve refund=%#v err=%v", approved, err)
	}
	approveReplay, err := repository.DecideCashRefund(ctx, decide(requested.Refund.ID, "refund-approve", strings.Repeat("c", 64), true))
	if err != nil || !approveReplay.Idempotent || approveReplay.Refund.Status != model.RefundStatusApproved {
		t.Fatalf("approve replay=%#v err=%v", approveReplay, err)
	}
	if _, err = repository.DecideCashRefund(ctx, decide(requested.Refund.ID, "refund-approve", strings.Repeat("b", 64), true)); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("approve hash conflict: %v", err)
	}
	completedCommand := complete(requested.Refund.ID, "refund-complete", strings.Repeat("d", 64), userID)
	completed, err := repository.CompleteCashRefund(ctx, completedCommand)
	if err != nil || completed.Idempotent || completed.Refund.Status != model.RefundStatusCompleted || completed.Transaction.Amount != 400 {
		t.Fatalf("complete refund=%#v err=%v", completed, err)
	}
	completedReplayCommand := complete(requested.Refund.ID, "refund-complete", strings.Repeat("d", 64), userID)
	completedReplay, err := repository.CompleteCashRefund(ctx, completedReplayCommand)
	if err != nil || !completedReplay.Idempotent || completedReplay.Transaction.ID != completed.Transaction.ID {
		t.Fatalf("complete replay=%#v err=%v", completedReplay, err)
	}
	completeConflict := complete(requested.Refund.ID, "refund-complete", strings.Repeat("c", 64), userID)
	if _, err = repository.CompleteCashRefund(ctx, completeConflict); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("complete hash conflict: %v", err)
	}
	var refundMovement struct {
		Amount              int64
		RefundTransactionID string `orm:"refund_transaction_id"`
	}
	if err = dao.CashMovements.Ctx(ctx).Fields("amount,refund_transaction_id").Where(do.CashMovements{TenantId: tenantID, StoreId: storeID, RefundTransactionId: completed.Transaction.ID}).Scan(&refundMovement); err != nil || refundMovement.Amount != -400 || refundMovement.RefundTransactionID != completed.Transaction.ID {
		t.Fatalf("refund movement=%#v err=%v", refundMovement, err)
	}
	for _, action := range []string{"refund.cash.requested", "refund.cash.approved", "refund.cash.completed"} {
		count, countErr := dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID, Action: action, ResourceId: requested.Refund.ID}).Count()
		if countErr != nil || count != 1 {
			t.Fatalf("refund audit action=%s count=%d err=%v", action, count, countErr)
		}
	}

	rejectedRequest, err := repository.RequestCashRefund(ctx, refundRequest("refund-reject-request", strings.Repeat("e", 64), 200))
	if err != nil {
		t.Fatal(err)
	}
	rejectCommand := decide(rejectedRequest.Refund.ID, "refund-reject", strings.Repeat("f", 64), false)
	rejected, err := repository.DecideCashRefund(ctx, rejectCommand)
	if err != nil || rejected.Refund.Status != model.RefundStatusRejected || rejected.Refund.RejectionReason != "declined" {
		t.Fatalf("reject refund=%#v err=%v", rejected, err)
	}
	if count, countErr := dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID, Action: "refund.cash.rejected", ResourceId: rejectedRequest.Refund.ID}).Count(); countErr != nil || count != 1 {
		t.Fatalf("refund rejected audit count=%d err=%v", count, countErr)
	}
	releaseRequest, err := repository.RequestCashRefund(ctx, refundRequest("refund-after-reject", strings.Repeat("6", 64), 200))
	if err != nil {
		t.Fatalf("rejected amount must be released: %v", err)
	}
	if _, err = repository.DecideCashRefund(ctx, decide(releaseRequest.Refund.ID, "refund-after-reject-decision", strings.Repeat("7", 64), false)); err != nil {
		t.Fatal(err)
	}

	refundErrs := make([]error, 2)
	refundResults := make([]model.CashRefundResult, 2)
	refundCommands := []model.CashRefundCommand{refundRequest("refund-concurrent-1", strings.Repeat("8", 64), 200), refundRequest("refund-concurrent-2", strings.Repeat("9", 64), 200)}
	wg = sync.WaitGroup{}
	for i := range refundCommands {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			refundResults[i], refundErrs[i] = repository.RequestCashRefund(context.Background(), refundCommands[i])
		}(i)
	}
	wg.Wait()
	refundSuccess, refundConflict := 0, 0
	var reservedRefund model.CashRefund
	for i := range refundErrs {
		if refundErrs[i] == nil {
			refundSuccess++
			reservedRefund = refundResults[i].Refund
		} else if gerror.Code(refundErrs[i]).Code() == consts.CodeConflict.Code() {
			refundConflict++
		} else {
			t.Fatalf("concurrent refund %d: %v", i, refundErrs[i])
		}
	}
	if refundSuccess != 1 || refundConflict != 1 {
		t.Fatalf("refund outcomes success=%d conflict=%d errors=%v", refundSuccess, refundConflict, refundErrs)
	}
	if _, err = repository.DecideCashRefund(ctx, decide(reservedRefund.ID, "refund-concurrent-release", strings.Repeat("0", 64), false)); err != nil {
		t.Fatal(err)
	}

	closedCandidate, err := repository.RequestCashRefund(ctx, refundRequest("refund-closed-request", strings.Repeat("1", 64), 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repository.DecideCashRefund(ctx, decide(closedCandidate.Refund.ID, "refund-closed-approve", strings.Repeat("2", 64), true)); err != nil {
		t.Fatal(err)
	}
	wrongComplete := complete(closedCandidate.Refund.ID, "refund-wrong-cashier", strings.Repeat("3", 64), otherUserID)
	if _, err = repository.CompleteCashRefund(ctx, wrongComplete); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("refund on another cashier shift: %v", err)
	}
	if count, countErr := dao.RefundTransactions.Ctx(ctx).Where(do.RefundTransactions{TenantId: tenantID, Id: wrongComplete.TransactionID}).Count(); countErr != nil || count != 0 {
		t.Fatalf("wrong-cashier refund must roll back count=%d err=%v", count, countErr)
	}

	closed, err := repository.CloseShift(ctx, tenantID, storeID, opened.ID, userID, 1550, "short", "close-1", now.Add(time.Hour))
	if err != nil || closed.ExpectedCashAmount == nil || *closed.ExpectedCashAmount != 1600 || closed.ActualCashAmount == nil || *closed.ActualCashAmount != 1550 || closed.VarianceAmount == nil || *closed.VarianceAmount != -50 {
		t.Fatalf("close: %#v %v", closed, err)
	}
	closedComplete := complete(closedCandidate.Refund.ID, "refund-closed-shift", strings.Repeat("4", 64), userID)
	if _, err = repository.CompleteCashRefund(ctx, closedComplete); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("refund on closed shift: %v", err)
	}
	if count, countErr := dao.RefundTransactions.Ctx(ctx).Where(do.RefundTransactions{TenantId: tenantID, Id: closedComplete.TransactionID}).Count(); countErr != nil || count != 0 {
		t.Fatalf("closed-shift refund must roll back count=%d err=%v", count, countErr)
	}
	if _, err = repository.CloseShift(ctx, tenantID, storeID, opened.ID, userID, 1950, "again", "close-2", now.Add(2*time.Hour)); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate close: %v", err)
	}
	closedPayment := paymentCommand("pay-closed", strings.Repeat("5", 64), 1, 1)
	if _, err = repository.CreateCashPayment(ctx, closedPayment); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("payment on closed shift: %v", err)
	}
	if count, countErr := dao.PaymentIntents.Ctx(ctx).Where(do.PaymentIntents{TenantId: tenantID, StoreId: storeID, Id: closedPayment.IntentID}).Count(); countErr != nil || count != 0 {
		t.Fatalf("closed-shift payment must roll back intent count=%d err=%v", count, countErr)
	}
	for name, query := range map[string]*gdb.Model{
		"payment intents":      dao.PaymentIntents.Ctx(ctx).Where(do.PaymentIntents{TenantId: tenantID, StoreId: storeID}),
		"payment attempts":     dao.PaymentAttempts.Ctx(ctx).Where(do.PaymentAttempts{TenantId: tenantID, StoreId: storeID}),
		"payment transactions": dao.PaymentTransactions.Ctx(ctx).Where(do.PaymentTransactions{TenantId: tenantID, StoreId: storeID}),
	} {
		count, countErr := query.Count()
		if countErr != nil || count != 2 {
			t.Fatalf("%s count=%d err=%v", name, count, countErr)
		}
	}
	refundFacts, err := dao.Refunds.Ctx(ctx).Where(do.Refunds{TenantId: tenantID, StoreId: storeID}).Count()
	if err != nil || refundFacts != 5 {
		t.Fatalf("refund count=%d err=%v", refundFacts, err)
	}
	refundTransactions, err := dao.RefundTransactions.Ctx(ctx).Where(do.RefundTransactions{TenantId: tenantID, StoreId: storeID}).Count()
	if err != nil || refundTransactions != 1 {
		t.Fatalf("refund transaction count=%d err=%v", refundTransactions, err)
	}
	audits, err := dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID}).Count()
	if err != nil || audits != 16 {
		t.Fatalf("audit count=%d err=%v", audits, err)
	}
	auditPage, err := repository.ListAuditEvents(ctx, tenantID, storeID, ListAuditEventsInput{Action: "refund.cash.completed", ResourceType: "refund", ResourceID: requested.Refund.ID, RequestID: completedCommand.RequestID, Page: 1, PageSize: 10})
	if err != nil || auditPage.Total != 1 || len(auditPage.Items) != 1 || auditPage.Items[0].StoreID != storeID || auditPage.Items[0].ActorUserID != userID || auditPage.Items[0].AfterData == nil {
		t.Fatalf("audit query=%#v err=%v", auditPage, err)
	}
	foreignAudits, err := repository.ListAuditEvents(ctx, tenantID, foreignStoreID, ListAuditEventsInput{Page: 1, PageSize: 10})
	if err != nil || foreignAudits.Total != 0 || len(foreignAudits.Items) != 0 {
		t.Fatalf("foreign audit query=%#v err=%v", foreignAudits, err)
	}
	pagedAudits, err := repository.ListAuditEvents(ctx, tenantID, storeID, ListAuditEventsInput{Page: 2, PageSize: 5})
	if err != nil || pagedAudits.Total != 16 || len(pagedAudits.Items) != 5 {
		t.Fatalf("paged audit query=%#v err=%v", pagedAudits, err)
	}
	movements, err := dao.CashMovements.Ctx(ctx).Where(do.CashMovements{TenantId: tenantID, StoreId: storeID, ShiftId: opened.ID}).Count()
	if err != nil || movements != 4 {
		t.Fatalf("movement count=%d err=%v", movements, err)
	}
}
func mustFinance(t *testing.T) func(sql.Result, error) {
	t.Helper()
	return func(_ sql.Result, err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
}
