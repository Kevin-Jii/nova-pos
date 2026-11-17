package model

import "time"

const (
	DiningStatusActive   uint8 = 1
	DiningStatusDisabled uint8 = 2
	DiningSessionOpen          = "open"
	DiningSessionClosed        = "closed"
)

type DiningArea struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	StoreID   string    `json:"storeId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sortOrder"`
	Status    uint8     `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type DiningTable struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"-"`
	StoreID     string         `json:"storeId"`
	AreaID      string         `json:"areaId"`
	Code        string         `json:"code"`
	Name        string         `json:"name"`
	Capacity    uint           `json:"capacity"`
	SortOrder   int            `json:"sortOrder"`
	Status      uint8          `json:"status"`
	Occupied    bool           `json:"occupied"`
	OpenSession *DiningSession `json:"openSession"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

type DiningSession struct {
	ID               string     `json:"id"`
	TenantID         string     `json:"-"`
	StoreID          string     `json:"storeId"`
	TableID          string     `json:"tableId"`
	GuestCount       uint       `json:"guestCount"`
	Status           string     `json:"status"`
	OpenedBy         string     `json:"openedBy,omitempty"`
	PlatformOpenedBy string     `json:"platformOpenedBy,omitempty"`
	OpenedAt         time.Time  `json:"openedAt"`
	ClosedBy         string     `json:"closedBy,omitempty"`
	PlatformClosedBy string     `json:"platformClosedBy,omitempty"`
	ClosedAt         *time.Time `json:"closedAt,omitempty"`
	Note             string     `json:"note"`
}
