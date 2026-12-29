package importexportshared

import "context"

type Adapter interface {
	ModuleName() string
	ValidateBusiness(ctx context.Context, s ModuleSchema, rows []map[string]any) []ValidationError
	MapToEntity(ctx context.Context, s ModuleSchema, row map[string]any) (any, error)
	Repository() RepositoryActions
}

type RepositoryActions interface {
	Insert(ctx context.Context, entities []any) (int, error)
	Update(ctx context.Context, entities []any) (int, error)
	ExportData(ctx context.Context, s ModuleSchema) ([]map[string]any, error)
	LoadReferences(ctx context.Context, s ModuleSchema) (map[string][]ReferenceItem, error)
}

type ReferenceItem struct {
	Key   string
	Value any
}
