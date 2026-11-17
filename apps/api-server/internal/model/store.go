package model

import "time"

const (
	StoreActive   uint = 1
	StoreDisabled uint = 2
)

type StoreSettings struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	Code               string    `json:"code"`
	Name               string    `json:"name"`
	Timezone           string    `json:"timezone"`
	BusinessDayCutoff  string    `json:"businessDayCutoff"`
	BusinessHoursStart string    `json:"businessHoursStart"`
	BusinessHoursEnd   string    `json:"businessHoursEnd"`
	Status             uint      `json:"status"`
	UpdatedAt          time.Time `json:"updatedAt"`
}
