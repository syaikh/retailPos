package category

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	importexportshared "retail-pos-system/internal/shared/importexport"
)

type adapter struct {
	repo *Repository
}

func NewAdapter(repo *Repository) importexportshared.Adapter {
	return &adapter{repo: repo}
}

func (a *adapter) ModuleName() string {
	return "categories"
}

func (a *adapter) ValidateBusiness(_ context.Context, _ importexportshared.ModuleSchema, _ []map[string]any) []importexportshared.ValidationError {
	return nil
}

func (a *adapter) MapToEntity(_ context.Context, _ importexportshared.ModuleSchema, row map[string]any) (any, error) {
	name, _ := row["Name"].(string)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	rowNum, _ := row["_row"].(int)
	slug, _ := row["Slug"].(string)
	desc, _ := row["Description"].(string)
	isActive := true
	if v, ok := row["IsActive"]; ok {
		isActive = parseBool(fmt.Sprintf("%v", v))
	}
	return ImportRow{
		Row:         rowNum,
		Name:        name,
		Slug:        slug,
		Description: desc,
		IsActive:    isActive,
	}, nil
}

func (a *adapter) Repository() importexportshared.RepositoryActions {
	return &categoryRepoAdapter{repo: a.repo}
}

type categoryRepoAdapter struct {
	repo *Repository
}

func (r *categoryRepoAdapter) Insert(ctx context.Context, entities []any) (int, error) {
	rows := make([]ImportRow, len(entities))
	for i, e := range entities {
		rows[i] = e.(ImportRow)
	}
	result := r.repo.BulkUpsertCategories(ctx, rows)
	if len(result.Errors) > 0 {
		return result.Inserted, fmt.Errorf("category import errors: %v", strings.Join(result.Errors, "; "))
	}
	return result.Inserted, nil
}

func (r *categoryRepoAdapter) Update(ctx context.Context, entities []any) (int, error) {
	rows := make([]ImportRow, len(entities))
	for i, e := range entities {
		rows[i] = e.(ImportRow)
	}
	result := r.repo.BulkUpsertCategories(ctx, rows)
	if len(result.Errors) > 0 {
		return result.Updated, fmt.Errorf("category import errors: %v", strings.Join(result.Errors, "; "))
	}
	return result.Updated, nil
}

func (r *categoryRepoAdapter) ExportData(ctx context.Context, _ importexportshared.ModuleSchema) ([]map[string]any, error) {
	categories, err := r.repo.GetAllCategoriesForExport(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, len(categories))
	for i, c := range categories {
		result[i] = map[string]any{
			"Name":        c.Name,
			"Slug":        c.Slug,
			"Description": c.Description,
			"IsActive":    strconv.FormatBool(c.IsActive),
		}
	}
	return result, nil
}

func (r *categoryRepoAdapter) LoadReferences(_ context.Context, _ importexportshared.ModuleSchema) (map[string][]importexportshared.ReferenceItem, error) {
	return nil, nil
}

func parseBool(v string) bool {
	switch v {
	case "true", "1", "yes", "Yes", "TRUE", "YES":
		return true
	}
	return false
}
