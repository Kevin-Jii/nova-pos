package model

import "time"

const (
	StoreActive   uint = 1
	StoreDisabled uint = 2
)

// StoreSettings 是门店基础设置聚合，金额字段使用最小货币单位（分）。
type StoreSettings struct {
	ID                           string    `json:"id"`
	TenantID                     string    `json:"tenantId"`
	Code                         string    `json:"code"`
	Name                         string    `json:"name"`
	Timezone                     string    `json:"timezone"`
	BusinessDayCutoff            string    `json:"businessDayCutoff"`
	BusinessHoursStart           string    `json:"businessHoursStart"`
	BusinessHoursEnd             string    `json:"businessHoursEnd"`
	ServiceChargeRateBasisPoints int       `json:"serviceChargeRateBasisPoints"`
	PackagingFeeAmount           int64     `json:"packagingFeeAmount"`
	RoundingMode                 string    `json:"roundingMode"`
	RefundApprovalRequired       bool      `json:"refundApprovalRequired"`
	Status                       uint      `json:"status"`
	UpdatedAt                    time.Time `json:"updatedAt"`
}

const (
	// StoreRoundingModeNone 表示不自动抹零。
	StoreRoundingModeNone = "none"
	// StoreRoundingModeRoundDownToYuan 表示向下抹零到整元（分位归零）。
	StoreRoundingModeRoundDownToYuan = "round_down_to_yuan"
)

// StorePricingRules 是下单时读取的门店计价规则。金额单位为分，服务费费率是万分比。
type StorePricingRules struct {
	ServiceChargeRateBasisPoints int
	PackagingFeeAmount           int64
	RoundingMode                 string
}
