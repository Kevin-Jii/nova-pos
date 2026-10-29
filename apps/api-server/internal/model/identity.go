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

type ManagedRole struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	DataScope string `json:"dataScope"`
	BuiltIn   bool   `json:"builtIn"`
	Status    uint   `json:"status"`
}

type ManagedStore struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status uint   `json:"status"`
}

type ManagedUser struct {
	ID          string         `json:"id"`
	Username    string         `json:"username"`
	DisplayName string         `json:"displayName"`
	Phone       string         `json:"phone,omitempty"`
	Status      uint           `json:"status"`
	Roles       []ManagedRole  `json:"roles"`
	Stores      []ManagedStore `json:"stores"`
	LastLoginAt *time.Time     `json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

type ManagedUserPage struct {
	Items    []ManagedUser `json:"items"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
	Total    int           `json:"total"`
}
