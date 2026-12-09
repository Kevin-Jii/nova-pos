package order

import "strings"

// paymentStatusSQL 必须与 ClassifyPaymentStatus 的判断顺序一致：已完成退款优先，其次未支付、部分支付、已付清。
const paymentStatusSQL = "CASE WHEN IFNULL(ref.refunded_amount,0) > 0 THEN 'refunded' WHEN IFNULL(pay.paid_amount,0) <= 0 THEN 'unpaid' WHEN IFNULL(pay.paid_amount,0) < o.total_amount THEN 'partial' ELSE 'paid' END"

const orderHistoryFromSQL = `
FROM orders o
LEFT JOIN dining_sessions s ON s.tenant_id=o.tenant_id AND s.store_id=o.store_id AND s.id=o.dining_session_id
LEFT JOIN dining_tables t ON t.tenant_id=o.tenant_id AND t.store_id=o.store_id AND t.id=s.table_id
LEFT JOIN (
    SELECT order_id, SUM(amount) paid_amount
    FROM payment_transactions
    WHERE tenant_id=? AND store_id=? AND status='succeeded'
    GROUP BY order_id
) pay ON pay.order_id=o.id
LEFT JOIN (
    SELECT order_id, SUM(requested_amount) refunded_amount
    FROM refunds
    WHERE tenant_id=? AND store_id=? AND status='completed'
    GROUP BY order_id
) ref ON ref.order_id=o.id
WHERE o.tenant_id=? AND o.store_id=?`

func buildOrderListQuery(tenantID, storeID string, query ListOrdersQuery) (countSQL, listSQL string, countArgs, listArgs []any) {
	args := []any{tenantID, storeID, tenantID, storeID, tenantID, storeID}
	where := orderHistoryFromSQL
	if query.OrderNoPrefix != "" {
		where += " AND o.order_no LIKE ? ESCAPE '\\\\'"
		args = append(args, escapeLikePrefix(query.OrderNoPrefix))
	}
	if query.CreatedFrom != nil {
		where += " AND o.created_at>=?"
		args = append(args, *query.CreatedFrom)
	}
	if query.CreatedToExclusive != nil {
		where += " AND o.created_at<?"
		args = append(args, *query.CreatedToExclusive)
	}
	if query.Status != "" {
		where += " AND o.status=?"
		args = append(args, query.Status)
	}
	if query.Incomplete {
		where += " AND o.status IN ('draft','confirmed','preparing','ready')"
	}
	if query.PaymentStatus != "" {
		where += " AND " + paymentStatusSQL + "=?"
		args = append(args, query.PaymentStatus)
	}
	if query.CashierID != "" {
		where += " AND (o.created_by=? OR EXISTS (SELECT 1 FROM payment_transactions cashier_pay WHERE cashier_pay.tenant_id=o.tenant_id AND cashier_pay.store_id=o.store_id AND cashier_pay.order_id=o.id AND cashier_pay.status='succeeded' AND cashier_pay.cashier_user_id=?))"
		args = append(args, query.CashierID, query.CashierID)
	}
	if query.TableID != "" {
		where += " AND s.table_id=?"
		args = append(args, query.TableID)
	}
	if query.SessionID != "" {
		where += " AND o.dining_session_id=?"
		args = append(args, query.SessionID)
	}
	if query.Source != "" {
		where += " AND o.source=?"
		args = append(args, query.Source)
	}
	if query.Acceptance != "" {
		where += " AND o.acceptance_status=?"
		args = append(args, query.Acceptance)
	}
	if query.Held != nil {
		if *query.Held {
			where += " AND o.held=1"
		} else {
			where += " AND o.held=0"
		}
	}
	countSQL = "SELECT COUNT(*) total " + where
	countArgs = append([]any(nil), args...)
	refundStatusSQL := "(SELECT CASE" +
		" WHEN EXISTS(SELECT 1 FROM payment_refunds pr WHERE pr.tenant_id=o.tenant_id AND pr.store_id=o.store_id AND pr.order_id=o.id AND pr.status='abnormal') THEN 'abnormal'" +
		" WHEN EXISTS(SELECT 1 FROM payment_refunds pr WHERE pr.tenant_id=o.tenant_id AND pr.store_id=o.store_id AND pr.order_id=o.id AND pr.status='processing') THEN 'processing'" +
		" WHEN EXISTS(SELECT 1 FROM payment_refunds pr WHERE pr.tenant_id=o.tenant_id AND pr.store_id=o.store_id AND pr.order_id=o.id AND pr.status='closed') THEN 'failed'" +
		" WHEN EXISTS(SELECT 1 FROM refunds rr WHERE rr.tenant_id=o.tenant_id AND rr.store_id=o.store_id AND rr.order_id=o.id AND rr.status IN ('pending','approved')) THEN 'pending'" +
		" WHEN EXISTS(SELECT 1 FROM refunds rr WHERE rr.tenant_id=o.tenant_id AND rr.store_id=o.store_id AND rr.order_id=o.id AND rr.status='completed') THEN 'completed'" +
		" ELSE '' END)"
	listSQL = "SELECT o.id,o.order_no,o.order_type,o.source,o.status,o.acceptance_status,o.reject_reason,o.pending_batch_no,o.held,o.guest_count,o.total_amount,IFNULL(o.created_by,'') created_by,o.created_at,IFNULL(s.table_id,'') table_id,IFNULL(t.code,'') table_code,IFNULL(pay.paid_amount,0) paid_amount,IFNULL(ref.refunded_amount,0) refunded_amount," + refundStatusSQL + " refund_status " + where + " ORDER BY o.created_at DESC, o.id DESC LIMIT ? OFFSET ?"
	listArgs = append(append([]any(nil), args...), query.PageSize, (query.Page-1)*query.PageSize)
	return countSQL, listSQL, countArgs, listArgs
}

func escapeLikePrefix(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value) + "%"
}
