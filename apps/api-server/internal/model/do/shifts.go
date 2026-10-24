// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Shifts is the golang structure of table shifts for DAO operations like Where/Data.
type Shifts struct {
	g.Meta             `orm:"table:shifts, do:true"`
	Id                 any         //
	TenantId           any         //
	StoreId            any         //
	DrawerId           any         //
	ShiftNo            any         //
	Status             any         // open, closed
	ActiveDrawerId     any         //
	OpenedBy           any         //
	OpenedAt           *gtime.Time //
	OpeningFloatAmount any         //
	ClosedBy           any         //
	ClosedAt           *gtime.Time //
	ExpectedCashAmount any         //
	ActualCashAmount   any         //
	VarianceAmount     any         //
	Note               any         //
	CreatedAt          *gtime.Time //
	UpdatedAt          *gtime.Time //
}
