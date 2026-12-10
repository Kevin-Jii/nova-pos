package finance

import "testing"

// TestMicropayChargeAmount 覆盖混合支付的付款码金额口径：0 收全部待付，
// 小于待付收指定金额，超过待付或为负数拒绝。
func TestMicropayChargeAmount(t *testing.T) {
	cases := []struct {
		name      string
		payable   int64
		requested int64
		want      int64
		wantErr   bool
	}{
		{name: "zero charges full payable", payable: 10000, requested: 0, want: 10000},
		{name: "partial amount for mixed payment", payable: 10000, requested: 3000, want: 3000},
		{name: "exact payable", payable: 10000, requested: 10000, want: 10000},
		{name: "remaining after cash partial", payable: 3000, requested: 0, want: 3000},
		{name: "over payable rejected", payable: 10000, requested: 10001, wantErr: true},
		{name: "negative rejected", payable: 10000, requested: -1, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := micropayChargeAmount(tc.payable, tc.requested)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("micropayChargeAmount(%d, %d) = %d, want error", tc.payable, tc.requested, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("micropayChargeAmount(%d, %d) error: %v", tc.payable, tc.requested, err)
			}
			if got != tc.want {
				t.Fatalf("micropayChargeAmount(%d, %d) = %d, want %d", tc.payable, tc.requested, got, tc.want)
			}
		})
	}
}
