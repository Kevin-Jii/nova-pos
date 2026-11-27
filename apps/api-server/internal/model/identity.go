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
	Audience       string
}

type MenuNode struct {
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	Route    string      `json:"route,omitempty"`
	Icon     string      `json:"icon,omitempty"`
	Type     string      `json:"type"`
	Children []*MenuNode `json:"children,omitempty"`
}

type PlatformAdminIdentity struct {
	ID           string
	Username     string
	DisplayName  string
	PasswordHash string
	Status       uint8
	TokenVersion uint
}

type PlatformAuthSession struct {
	ID               string
	PlatformAdminID  string
	RefreshTokenHash string
	TokenVersion     uint
	DeviceID         string
	UserAgent        string
	IPAddress        string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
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

type ManagedTenant struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Status    uint      `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ManagedTenantPage struct {
	Items    []ManagedTenant `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Total    int             `json:"total"`
}

type ManagedRole struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	DataScope   string    `json:"dataScope"`
	BuiltIn     bool      `json:"builtIn"`
	Status      uint      `json:"status"`
	MemberCount int       `json:"memberCount,omitempty"`
	CreatedAt   time.Time `json:"createdAt,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty"`
}

type ManagedStore struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Timezone          string `json:"timezone,omitempty"`
	BusinessDayCutoff string `json:"businessDayCutoff,omitempty"`
	Status            uint   `json:"status"`
}

type ManagedUser struct {
	ID             string         `json:"id"`
	Username       string         `json:"username"`
	DisplayName    string         `json:"displayName"`
	Phone          string         `json:"phone,omitempty"`
	Status         uint           `json:"status"`
	DepartmentID   string         `json:"departmentId,omitempty"`
	DepartmentName string         `json:"departmentName,omitempty"`
	Roles          []ManagedRole  `json:"roles"`
	Stores         []ManagedStore `json:"stores"`
	LastLoginAt    *time.Time     `json:"lastLoginAt,omitempty"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
}

type ManagedUserPage struct {
	Items    []ManagedUser `json:"items"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
	Total    int           `json:"total"`
}

type ManagedDepartment struct {
	ID        string              `json:"id"`
	ParentID  string              `json:"parentId,omitempty"`
	Code      string              `json:"code"`
	Name      string              `json:"name"`
	SortOrder int                 `json:"sortOrder"`
	Status    uint                `json:"status"`
	Remark    string              `json:"remark,omitempty"`
	Children  []ManagedDepartment `json:"children"`
	CreatedAt time.Time           `json:"createdAt"`
	UpdatedAt time.Time           `json:"updatedAt"`
}

type ManagedDepartmentList struct {
	Items []ManagedDepartment `json:"items"`
}

type ManagedPermission struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

type ManagedMenu struct {
	ID             string         `json:"id"`
	ParentID       string         `json:"parentId,omitempty"`
	Code           string         `json:"code"`
	Name           string         `json:"name"`
	Route          string         `json:"route,omitempty"`
	Icon           string         `json:"icon,omitempty"`
	PermissionCode string         `json:"permissionCode,omitempty"`
	Type           string         `json:"type"`
	SortOrder      int            `json:"sortOrder"`
	Visible        bool           `json:"visible"`
	Audience       string         `json:"audience,omitempty"`
	Children       []*ManagedMenu `json:"children,omitempty"`
}

type PermissionModule struct {
	Module      string              `json:"module"`
	Name        string              `json:"name"`
	Permissions []ManagedPermission `json:"permissions"`
}

type PermissionTree struct {
	Modules []PermissionModule `json:"modules"`
	Menus   []ManagedMenu      `json:"menus"`
}

type ManagedRoleDetail struct {
	ManagedRole
	Permissions []ManagedPermission `json:"permissions"`
	Menus       []ManagedMenu       `json:"menus"`
	MemberCount int                 `json:"memberCount"`
	CreatedAt   time.Time           `json:"createdAt"`
	UpdatedAt   time.Time           `json:"updatedAt"`
}

type ManagedRolePage struct {
	Items    []ManagedRoleDetail `json:"items"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
	Total    int                 `json:"total"`
}

type ManagedRoleMember struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"displayName"`
	Phone       string     `json:"phone,omitempty"`
	Status      uint       `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type ManagedRoleMemberPage struct {
	Items    []ManagedRoleMember `json:"items"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
	Total    int                 `json:"total"`
}
