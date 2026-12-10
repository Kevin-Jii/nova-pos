package main

// 云端客户端·桌台：区域/桌台维护、桌码与就餐会话（自 cloud_client.go 拆分）。

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type DiningAreaDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint8  `json:"status"`
}

type DiningSessionDTO struct {
	ID                string `json:"id"`
	TableID           string `json:"tableId"`
	GuestCount        uint   `json:"guestCount"`
	ServiceMode       string `json:"serviceMode"`
	Status            string `json:"status"`
	OpenedAt          string `json:"openedAt"`
	Note              string `json:"note"`
	CookingOrderCount int    `json:"cookingOrderCount"`
	ReadyOrderCount   int    `json:"readyOrderCount"`
	ActiveOrderID     string `json:"activeOrderId,omitempty"`
	ActiveOrderTotal  int64  `json:"activeOrderTotal,omitempty"`
	ActiveOrderStatus string `json:"activeOrderStatus,omitempty"`
	OrderTotal        int64  `json:"orderTotal"`
	PaidAmount        int64  `json:"paidAmount"`
	UnpaidAmount      int64  `json:"unpaidAmount"`
}

type DiningTableDTO struct {
	ID              string            `json:"id"`
	AreaID          string            `json:"areaId"`
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	Capacity        uint              `json:"capacity"`
	SortOrder       int               `json:"sortOrder"`
	Status          uint8             `json:"status"`
	QrToken         string            `json:"qrToken,omitempty"`
	QrStatus        uint8             `json:"qrStatus"`
	QrScanCount     int64             `json:"qrScanCount"`
	QrLastScannedAt string            `json:"qrLastScannedAt,omitempty"`
	Occupied        bool              `json:"occupied"`
	FloorStatus     string            `json:"floorStatus"`
	OpenSession     *DiningSessionDTO `json:"openSession"`
}

type DiningAreaListDTO struct {
	Items []DiningAreaDTO `json:"items"`
}

type DiningTableListDTO struct {
	Items []DiningTableDTO `json:"items"`
}

type OpenDiningSessionInput struct {
	GuestCount  uint   `json:"guestCount"`
	ServiceMode string `json:"serviceMode"`
	Note        string `json:"note,omitempty"`
}

type CreateDiningAreaInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type CreateDiningTableInput struct {
	AreaID    string `json:"areaId,omitempty"`
	Code      string `json:"code,omitempty"`
	Name      string `json:"name,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Capacity  uint   `json:"capacity"`
	SortOrder int    `json:"sortOrder,omitempty"`
}

type UpdateDiningAreaInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type ReorderDiningAreasInput struct {
	AreaIDs []string `json:"areaIds"`
}

type UpdateDiningTableInput struct {
	AreaID    string `json:"areaId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Capacity  uint   `json:"capacity"`
	SortOrder int    `json:"sortOrder"`
}

type TableSaleInput struct {
	OrderType        string          `json:"orderType"`
	SessionID        string          `json:"sessionId"`
	PublicationID    string          `json:"publicationId"`
	Items            []QuickSaleItem `json:"items"`
	GuestCount       uint            `json:"guestCount"`
	Note             string          `json:"note,omitempty"`
	ExpectedAmount   int64           `json:"expectedAmount"`
	ActiveOrderID    string          `json:"activeOrderId,omitempty"`
	ActiveOrderTotal int64           `json:"activeOrderTotal"`
	ShiftID          string          `json:"shiftId,omitempty"`
	ReceivedAmount   int64           `json:"receivedAmount"`
	Pay              bool            `json:"pay"`
}

// diningBase 返回当前门店堂食接口的基础路径。
func (c *CloudClient) diningBase() (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	return apiBasePath + "/stores/" + url.PathEscape(store) + "/dining", nil
}

// ListDiningAreas 向云端发起列出就餐区域的请求。
func (c *CloudClient) ListDiningAreas(ctx context.Context) (DiningAreaListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaListDTO{}, err
	}
	var out DiningAreaListDTO
	if err = c.request(ctx, http.MethodGet, base+"/areas", nil, "", &out); err != nil {
		if isNetworkError(err) {
			c.mu.RLock()
			store := c.storeID
			c.mu.RUnlock()
			var cached DiningAreaListDTO
			if c.loadSnapshot("floor-areas.json", store, &cached) {
				return cached, nil
			}
		}
		return DiningAreaListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningAreaDTO{}
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	c.persistSnapshot("floor-areas.json", store, out)
	return out, nil
}

// ListDiningTables 向云端发起列出桌台的请求。
func (c *CloudClient) ListDiningTables(ctx context.Context) (DiningTableListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableListDTO{}, err
	}
	var out DiningTableListDTO
	if err = c.request(ctx, http.MethodGet, base+"/tables", nil, "", &out); err != nil {
		if isNetworkError(err) {
			c.mu.RLock()
			store := c.storeID
			c.mu.RUnlock()
			var cached DiningTableListDTO
			if c.loadSnapshot("floor-tables.json", store, &cached) {
				return cached, nil
			}
		}
		return DiningTableListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningTableDTO{}
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	c.persistSnapshot("floor-tables.json", store, out)
	return out, nil
}

// CreateDiningArea 向云端发起创建就餐区域的请求。
func (c *CloudClient) CreateDiningArea(ctx context.Context, in CreateDiningAreaInput) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPost, base+"/areas", in, "", &out)
	return out, err
}

// CreateDiningTable 向云端发起创建桌台的请求。
func (c *CloudClient) CreateDiningTable(ctx context.Context, in CreateDiningTableInput) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPost, base+"/tables", in, "", &out)
	return out, err
}

// UpdateDiningArea 向云端发起更新就餐区域编码、名称和排序的请求。
func (c *CloudClient) UpdateDiningArea(ctx context.Context, areaID string, in UpdateDiningAreaInput) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	areaID = strings.TrimSpace(areaID)
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if areaID == "" || in.Code == "" || in.Name == "" {
		return DiningAreaDTO{}, fmt.Errorf("请填写区域编码和名称")
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPut, base+"/areas/"+url.PathEscape(areaID), in, "", &out)
	return out, err
}

// ReorderDiningAreas 向云端发起按给定顺序重排全部就餐区域的请求。
func (c *CloudClient) ReorderDiningAreas(ctx context.Context, in ReorderDiningAreasInput) (DiningAreaListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaListDTO{}, err
	}
	if len(in.AreaIDs) == 0 {
		return DiningAreaListDTO{}, fmt.Errorf("请按当前区域完整排序")
	}
	var out DiningAreaListDTO
	if err = c.request(ctx, http.MethodPut, base+"/area-order", in, "", &out); err != nil {
		return DiningAreaListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningAreaDTO{}
	}
	return out, nil
}

// SetDiningAreaStatus 向云端发起启用或停用就餐区域的请求。
func (c *CloudClient) SetDiningAreaStatus(ctx context.Context, areaID string, status uint8) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	areaID = strings.TrimSpace(areaID)
	if areaID == "" || (status != 1 && status != 2) {
		return DiningAreaDTO{}, fmt.Errorf("请选择要启用或停用的区域")
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPut, base+"/areas/"+url.PathEscape(areaID)+"/status", map[string]any{"status": status}, "", &out)
	return out, err
}

// UpdateDiningTable 向云端发起更新桌号、名称、容纳人数和所属区域的请求。
func (c *CloudClient) UpdateDiningTable(ctx context.Context, tableID string, in UpdateDiningTableInput) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	in.AreaID, in.Code, in.Name = strings.TrimSpace(in.AreaID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if tableID == "" || in.AreaID == "" || in.Code == "" || in.Name == "" || in.Capacity == 0 || in.Capacity > 65535 {
		return DiningTableDTO{}, fmt.Errorf("请填写桌号、名称、所属区域和容纳人数")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID), in, "", &out)
	return out, err
}

// SetDiningTableStatus 向云端发起启用或停用桌台的请求。
func (c *CloudClient) SetDiningTableStatus(ctx context.Context, tableID string, status uint8) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || (status != 1 && status != 2) {
		return DiningTableDTO{}, fmt.Errorf("请选择要启用或停用的桌台")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID)+"/status", map[string]any{"status": status}, "", &out)
	return out, err
}

// SetTableQRStatus 向云端发起启用或停用桌码的请求（与桌台启停独立）。
func (c *CloudClient) SetTableQRStatus(ctx context.Context, tableID string, status uint8) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || (status != 1 && status != 2) {
		return DiningTableDTO{}, fmt.Errorf("请选择要启用或停用的桌码")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID)+"/qr-status", map[string]any{"status": status}, "", &out)
	return out, err
}

// ResetTableQR 向云端发起重置桌码 token 的请求，旧桌码立即失效。
func (c *CloudClient) ResetTableQR(ctx context.Context, tableID string) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" {
		return DiningTableDTO{}, fmt.Errorf("请选择要重置桌码的桌台")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPost, base+"/tables/"+url.PathEscape(tableID)+"/qr-reset", nil, "", &out)
	return out, err
}

type TableMiniCodeDTO struct {
	ContentType string `json:"contentType"`
	ImageBase64 string `json:"imageBase64"`
}

// GetTableMiniCode 向云端获取桌台的小程序码图片（微信服务端接口生成）。
// version 指定小程序码版本（release / trial / develop），为空时用服务端配置的默认版本。
func (c *CloudClient) GetTableMiniCode(ctx context.Context, tableID, version string) (TableMiniCodeDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return TableMiniCodeDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" {
		return TableMiniCodeDTO{}, fmt.Errorf("请选择要生成桌码的桌台")
	}
	path := base + "/tables/" + url.PathEscape(tableID) + "/mini-code"
	if version = strings.TrimSpace(version); version != "" {
		query := url.Values{}
		query.Set("version", version)
		path += "?" + query.Encode()
	}
	var out TableMiniCodeDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// OpenDiningSession 向云端发起开启桌台就餐会话的请求。
func (c *CloudClient) OpenDiningSession(ctx context.Context, tableID string, in OpenDiningSessionInput) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || in.GuestCount == 0 || (in.ServiceMode != "dine_in" && in.ServiceMode != "takeaway") {
		return DiningSessionDTO{}, fmt.Errorf("请选择堂食或打包，并填写就餐人数")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/tables/"+url.PathEscape(tableID)+"/sessions", in, "", &out)
	return out, err
}

// CloseDiningSession 向云端发起关闭桌台就餐会话的请求。
func (c *CloudClient) CloseDiningSession(ctx context.Context, sessionID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要关闭的桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/close", map[string]any{}, "", &out)
	return out, err
}

// TransferDiningSession 向云端发起转台请求：把会话整体移到目标空闲桌台。
func (c *CloudClient) TransferDiningSession(ctx context.Context, sessionID, targetTableID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	targetTableID = strings.TrimSpace(targetTableID)
	if sessionID == "" || targetTableID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要转台的桌台和目标桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/transfer", map[string]any{"targetTableId": targetTableID}, "", &out)
	return out, err
}

// MergeDiningSession 向云端发起并台请求：把源会话未结束订单合并到目标桌台会话。
func (c *CloudClient) MergeDiningSession(ctx context.Context, sessionID, targetTableID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	targetTableID = strings.TrimSpace(targetTableID)
	if sessionID == "" || targetTableID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要并台的桌台和目标桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/merge", map[string]any{"targetTableId": targetTableID}, "", &out)
	return out, err
}
