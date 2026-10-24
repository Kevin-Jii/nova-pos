package model

import "time"

type UserIdentity struct {
	ID           string
	TenantID     string
	Username     string
	DisplayName  string
	PasswordHash string
	Status       uint8
	TokenVersion uint
}

type StoreScope struct {
	StoreID string `json:"storeId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type RoleGrant struct {
	RoleID          string
	DataScope       string
	PermissionCodes []string
	MenuCodes       []string
}

type MenuDefinition struct {
	ID             string
	ParentID       string
	Code           string
	Name           string
	Route          string
	Icon           string
	PermissionCode string
	Type           string
	SortOrder      int
	Visible        bool
}

type MenuNode struct {
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	Route    string      `json:"route,omitempty"`
	Icon     string      `json:"icon,omitempty"`
	Type     string      `json:"type"`
	Children []*MenuNode `json:"children,omitempty"`
}

type AuthSession struct {
	ID               string
	TenantID         string
	UserID           string
	RefreshTokenHash string
	TokenVersion     uint
	DeviceID         string
	UserAgent        string
	IPAddress        string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
}
