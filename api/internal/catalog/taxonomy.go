package catalog

import (
	"context"
	"slices"
	"strings"

	"github.com/yueli-official/foundation/go/identifier"

	"github.com/yueli-official/nav/api/contracts/iconcontract"
	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navcause"
)

func (s *Service) AdminStructure(ctx context.Context) (*Catalog, error) {
	return s.catalog(ctx, dao.LinkFilter{})
}

func (s *Service) CreateCategory(ctx context.Context, input model.Category) (*model.Category, error) {
	category, err := validateCategory(input)
	if err != nil {
		return nil, err
	}
	category.ID = identifier.MustNew().String()
	var insertErr error
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		insertErr = store.InsertCategoryWithHook(ctx, category, s.taxonomyAuditHook(ctx, "category", category.ID, 0))
	} else {
		insertErr = s.store.InsertCategory(ctx, category)
	}
	if insertErr != nil {
		return nil, insertErr
	}
	return category, nil
}

func (s *Service) UpdateCategory(ctx context.Context, id string, input model.Category) (*model.Category, error) {
	input.ID = strings.TrimSpace(id)
	category, err := validateCategory(input)
	if err != nil {
		return nil, err
	}
	var updated bool
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		updated, err = store.UpdateCategoryWithHook(ctx, category, s.taxonomyAuditHook(ctx, "category", category.ID, 0))
	} else {
		updated, err = s.store.UpdateCategory(ctx, category)
	}
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, navcause.NotFound(id)
	}
	return category, nil
}

func (s *Service) DeleteCategory(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	var deleted bool
	var err error
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		deleted, err = store.DeleteCategoryWithHook(ctx, id, s.taxonomyAuditHook(ctx, "category", id, 0))
	} else {
		deleted, err = s.store.DeleteCategory(ctx, id)
	}
	if err != nil {
		return err
	}
	if !deleted {
		return navcause.Conflict(strings.TrimSpace(id))
	}
	return nil
}

func (s *Service) CreateGroup(ctx context.Context, input model.Group) (*model.Group, error) {
	group, err := s.validateGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	group.ID = identifier.MustNew().String()
	var insertErr error
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		insertErr = store.InsertGroupWithHook(ctx, group, s.taxonomyAuditHook(ctx, "group", group.ID, 0))
	} else {
		insertErr = s.store.InsertGroup(ctx, group)
	}
	if insertErr != nil {
		return nil, insertErr
	}
	return group, nil
}

func (s *Service) UpdateGroup(ctx context.Context, id string, input model.Group) (*model.Group, error) {
	input.ID = strings.TrimSpace(id)
	group, err := s.validateGroup(ctx, input)
	if err != nil {
		return nil, err
	}
	var updated bool
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		updated, err = store.UpdateGroupWithHook(ctx, group, s.taxonomyAuditHook(ctx, "group", group.ID, 0))
	} else {
		updated, err = s.store.UpdateGroup(ctx, group)
	}
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, navcause.NotFound(id)
	}
	return group, nil
}

func (s *Service) DeleteGroup(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	var deleted bool
	var err error
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		deleted, err = store.DeleteGroupWithHook(ctx, id, s.taxonomyAuditHook(ctx, "group", id, 0))
	} else {
		deleted, err = s.store.DeleteGroup(ctx, id)
	}
	if err != nil {
		return err
	}
	if !deleted {
		return navcause.Conflict(strings.TrimSpace(id))
	}
	return nil
}

func (s *Service) Tags(ctx context.Context, query string) ([]*model.Tag, error) {
	return s.store.Tags(ctx, strings.TrimSpace(query))
}

func (s *Service) RenameTag(ctx context.Context, source, target string) (int, error) {
	source, target = strings.TrimSpace(source), strings.TrimSpace(target)
	if source == "" || target == "" {
		return 0, navcause.Validation("tag", "required", nil)
	}
	if strings.EqualFold(source, target) {
		return 0, navcause.Validation("target", "different", nil)
	}
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		return store.RenameTagWithHook(ctx, source, target, s.taxonomyAuditHook(ctx, "tag", source, 0))
	}
	return s.store.RenameTag(ctx, source, target)
}

func (s *Service) DeleteTag(ctx context.Context, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, navcause.Validation("name", "required", nil)
	}
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		return store.DeleteTagWithHook(ctx, name, s.taxonomyAuditHook(ctx, "tag", name, 0))
	}
	return s.store.DeleteTag(ctx, name)
}

func validateCategory(input model.Category) (*model.Category, error) {
	input.ID = strings.TrimSpace(input.ID)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Icon = strings.TrimSpace(input.Icon)
	if input.Title == "" {
		return nil, navcause.Validation("title", "required", nil)
	}
	if input.Icon == "" {
		input.Icon = "i-tabler-folder"
	}
	if !iconcontract.IsCategoryTablerIcon(input.Icon) {
		return nil, navcause.Validation("icon", "one_of", map[string]any{"allowed": iconcontract.CategoryTablerIcons()})
	}
	if input.SortOrder < 0 {
		return nil, navcause.Validation("sortOrder", "minimum", map[string]any{"min": 0})
	}
	return &input, nil
}

func (s *Service) validateGroup(ctx context.Context, input model.Group) (*model.Group, error) {
	input.ID = strings.TrimSpace(input.ID)
	input.CategoryID = strings.TrimSpace(input.CategoryID)
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if input.CategoryID == "" {
		return nil, navcause.Validation("categoryId", "required", nil)
	}
	if input.Title == "" {
		return nil, navcause.Validation("title", "required", nil)
	}
	if input.SortOrder < 0 {
		return nil, navcause.Validation("sortOrder", "minimum", map[string]any{"min": 0})
	}
	categories, err := s.store.Categories(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(categories, func(category *model.Category) bool { return category.ID == input.CategoryID }) {
		return nil, navcause.Validation("categoryId", "not_found", nil)
	}
	return &input, nil
}
