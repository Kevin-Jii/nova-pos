package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// PrinterTemplateDTO 是某台打印机的一套小票模板。
type PrinterTemplateDTO struct {
	ID        string `json:"id"`
	PrinterID string `json:"printerId"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	IsDefault bool   `json:"isDefault"`
}

// SavePrinterTemplateInput 是保存模板的桥接入参（ID 空为新建）。
type SavePrinterTemplateInput struct {
	PrinterID string `json:"printerId"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	IsDefault bool   `json:"isDefault"`
}

// ListPrinterTemplates 列出某台打印机的模板。
func (a *App) ListPrinterTemplates(printerID string) ([]PrinterTemplateDTO, error) {
	return a.cloud.ListPrinterTemplates(a.ctx, printerID)
}

// SavePrinterTemplate 新增或更新一套模板，返回保存后的列表。
func (a *App) SavePrinterTemplate(in SavePrinterTemplateInput) ([]PrinterTemplateDTO, error) {
	return a.cloud.SavePrinterTemplate(a.ctx, in)
}

// DeletePrinterTemplate 删除一套模板，返回剩余列表。
func (a *App) DeletePrinterTemplate(printerID, templateID string) ([]PrinterTemplateDTO, error) {
	return a.cloud.DeletePrinterTemplate(a.ctx, printerID, templateID)
}

func (c *CloudClient) ListPrinterTemplates(ctx context.Context, printerID string) ([]PrinterTemplateDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return nil, err
	}
	var out struct {
		Templates []PrinterTemplateDTO `json:"templates"`
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/printers/" + url.PathEscape(strings.TrimSpace(printerID)) + "/templates"
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return nil, err
	}
	if out.Templates == nil {
		out.Templates = []PrinterTemplateDTO{}
	}
	return out.Templates, nil
}

func (c *CloudClient) SavePrinterTemplate(ctx context.Context, in SavePrinterTemplateInput) ([]PrinterTemplateDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.PrinterID) == "" {
		return nil, fmt.Errorf("缺少打印机")
	}
	var out struct {
		Templates []PrinterTemplateDTO `json:"templates"`
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/printers/" + url.PathEscape(in.PrinterID) + "/templates"
	body := map[string]any{"id": in.ID, "name": in.Name, "content": in.Content, "isDefault": in.IsDefault}
	if err = c.request(ctx, http.MethodPost, path, body, "", &out); err != nil {
		return nil, err
	}
	if out.Templates == nil {
		out.Templates = []PrinterTemplateDTO{}
	}
	return out.Templates, nil
}

func (c *CloudClient) DeletePrinterTemplate(ctx context.Context, printerID, templateID string) ([]PrinterTemplateDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return nil, err
	}
	var out struct {
		Templates []PrinterTemplateDTO `json:"templates"`
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/printers/" + url.PathEscape(strings.TrimSpace(printerID)) + "/templates/" + url.PathEscape(strings.TrimSpace(templateID))
	if err = c.request(ctx, http.MethodDelete, path, nil, "", &out); err != nil {
		return nil, err
	}
	if out.Templates == nil {
		out.Templates = []PrinterTemplateDTO{}
	}
	return out.Templates, nil
}
