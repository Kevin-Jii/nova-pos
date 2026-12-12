package printer

import (
	"context"
	"strings"

	"api-server/internal/model"
)

// TemplateRepository 是按打印机小票模板的可选仓储能力。
type TemplateRepository interface {
	ListPrinterTemplates(ctx context.Context, tenantID, storeID, printerID string) ([]model.PrinterTemplate, error)
	SavePrinterTemplate(ctx context.Context, tenantID, storeID string, tpl model.PrinterTemplate) error
	DeletePrinterTemplate(ctx context.Context, tenantID, storeID, printerID, templateID string) error
	DefaultPrinterTemplate(ctx context.Context, tenantID, storeID, printerID string) (string, error)
}

func (s *Service) templates() (TemplateRepository, bool) {
	repo, ok := s.repository.(TemplateRepository)
	return repo, ok && repo != nil
}

// ListPrinterTemplates 列出某台打印机的模板列表。
func (s *Service) ListPrinterTemplates(ctx context.Context, actor Actor, storeID, printerID string) ([]model.PrinterTemplate, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	repo, ok := s.templates()
	if !ok {
		return []model.PrinterTemplate{}, nil
	}
	list, err := repo.ListPrinterTemplates(ctx, actor.TenantID, storeID, printerID)
	if err != nil {
		return nil, preserveCode(err, "读取打印机模板")
	}
	if list == nil {
		list = []model.PrinterTemplate{}
	}
	return list, nil
}

// SavePrinterTemplateInput 是保存模板入参（ID 空为新建）。
type SavePrinterTemplateInput struct {
	ID        string
	Name      string
	Content   string
	IsDefault bool
}

// SavePrinterTemplate 新增或更新一套模板并返回保存后的列表。
func (s *Service) SavePrinterTemplate(ctx context.Context, actor Actor, storeID, printerID string, in SavePrinterTemplateInput) ([]model.PrinterTemplate, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	repo, ok := s.templates()
	if !ok {
		return []model.PrinterTemplate{}, nil
	}
	id := strings.TrimSpace(in.ID)
	if id == "" {
		id = s.newID()
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "未命名模板"
	}
	tpl := model.PrinterTemplate{ID: id, PrinterID: printerID, Name: name, Content: in.Content, IsDefault: in.IsDefault}
	if err := repo.SavePrinterTemplate(ctx, actor.TenantID, storeID, tpl); err != nil {
		return nil, preserveCode(err, "保存打印机模板")
	}
	return s.ListPrinterTemplates(ctx, actor, storeID, printerID)
}

// DeletePrinterTemplate 删除一套模板并返回剩余列表。
func (s *Service) DeletePrinterTemplate(ctx context.Context, actor Actor, storeID, printerID, templateID string) ([]model.PrinterTemplate, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	repo, ok := s.templates()
	if !ok {
		return []model.PrinterTemplate{}, nil
	}
	if err := repo.DeletePrinterTemplate(ctx, actor.TenantID, storeID, printerID, templateID); err != nil {
		return nil, preserveCode(err, "删除打印机模板")
	}
	return s.ListPrinterTemplates(ctx, actor, storeID, printerID)
}
