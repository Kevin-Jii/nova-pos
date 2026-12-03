package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type GetStoreSettingsReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/settings" tags:"门店设置" method:"get" summary:"查询当前门店设置" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetStoreSettingsRes model.StoreSettings

type UpdateStoreSettingsReq struct {
	g.Meta                       `path:"/api/v1/stores/{storeId}/settings" tags:"门店设置" method:"put" summary:"更新当前门店设置" security:"Bearer"`
	StoreID                      string `json:"storeId" in:"path" v:"required|length:1,26"`
	Name                         string `json:"name" v:"required|length:1,128"`
	Timezone                     string `json:"timezone" v:"required|length:1,64"`
	BusinessDayCutoff            string `json:"businessDayCutoff" v:"required|length:4,8"`
	BusinessHoursStart           string `json:"businessHoursStart" v:"required|length:4,8"`
	BusinessHoursEnd             string `json:"businessHoursEnd" v:"required|length:4,8"`
	ServiceChargeRateBasisPoints int    `json:"serviceChargeRateBasisPoints" v:"min:0|max:10000"`
	PackagingFeeAmount           int64  `json:"packagingFeeAmount" v:"min:0"`
	RoundingMode                 string `json:"roundingMode" v:"required|in:none,round_down_to_yuan"`
	RefundApprovalRequired       bool   `json:"refundApprovalRequired"`
}
type UpdateStoreSettingsRes model.StoreSettings

type SetStoreStatusReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/status" tags:"门店设置" method:"put" summary:"启用或停用当前门店" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	Status  uint   `json:"status" v:"required|in:1,2"`
}
type SetStoreStatusRes model.StoreSettings
