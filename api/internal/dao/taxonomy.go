package dao

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/yueli-official/nav/api/internal/model"
)

type categoryMutation struct {
	Title       string `orm:"title"`
	Description string `orm:"description"`
	Icon        string `orm:"icon"`
	SortOrder   int    `orm:"sort_order"`
}

type categoryInsertMutation struct {
	ID          string `orm:"id"`
	Title       string `orm:"title"`
	Description string `orm:"description"`
	Icon        string `orm:"icon"`
	SortOrder   int    `orm:"sort_order"`
}

type groupMutation struct {
	CategoryID  string `orm:"category_id"`
	Title       string `orm:"title"`
	Description string `orm:"description"`
	SortOrder   int    `orm:"sort_order"`
}

type groupInsertMutation struct {
	ID          string `orm:"id"`
	CategoryID  string `orm:"category_id"`
	Title       string `orm:"title"`
	Description string `orm:"description"`
	SortOrder   int    `orm:"sort_order"`
}

func (p *PG) Categories(ctx context.Context) ([]*model.Category, error) {
	var categories []*model.Category
	err := p.db.Model(tCategories).Ctx(ctx).OrderAsc("sort_order").OrderAsc("title").Scan(&categories)
	return categories, gerror.Wrap(err, "list navigation categories")
}

func (p *PG) Groups(ctx context.Context) ([]*model.Group, error) {
	var groups []*model.Group
	err := p.db.Model(tGroups).Ctx(ctx).OrderAsc("sort_order").OrderAsc("title").Scan(&groups)
	return groups, gerror.Wrap(err, "list navigation groups")
}

func (p *PG) Tags(ctx context.Context, query string) ([]*model.Tag, error) {
	args := []any{}
	where := ""
	if strings.TrimSpace(query) != "" {
		where = "WHERE tag ILIKE ?"
		args = append(args, "%"+strings.TrimSpace(query)+"%")
	}
	rows, err := p.db.Ctx(ctx).Raw(`
		SELECT tag AS name, COUNT(*)::int AS link_count
		FROM nav_links CROSS JOIN LATERAL jsonb_array_elements_text(tags) AS tag
		`+where+`
		GROUP BY tag
		ORDER BY COUNT(*) DESC, tag ASC`, args...).All()
	if err != nil {
		return nil, gerror.Wrap(err, "list navigation tags")
	}
	tags := make([]*model.Tag, 0, len(rows))
	for _, row := range rows {
		tags = append(tags, &model.Tag{Name: row["name"].String(), LinkCount: row["link_count"].Int()})
	}
	return tags, nil
}

func (p *PG) RenameTag(ctx context.Context, source, target string) (int, error) {
	return p.RenameTagWithHook(ctx, source, target, nil)
}

func (p *PG) RenameTagWithHook(ctx context.Context, source, target string, hook TransactionHook) (int, error) {
	needle, _ := json.Marshal([]string{source})
	changed := 0
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Ctx(ctx).Exec(`
		UPDATE nav_links
		SET tags = (
			SELECT COALESCE(jsonb_agg(value), '[]'::jsonb)
			FROM (
				SELECT DISTINCT CASE WHEN tag = ? THEN ? ELSE tag END AS value
				FROM jsonb_array_elements_text(nav_links.tags) AS tag
			) normalized
		), updated_at = NOW()
		WHERE tags @> ?::jsonb`, source, target, string(needle))
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		changed = int(affected)
		return runTransactionHook(ctx, tx, hook)
	})
	return changed, gerror.Wrap(err, "rename navigation tag")
}

func (p *PG) DeleteTag(ctx context.Context, name string) (int, error) {
	return p.DeleteTagWithHook(ctx, name, nil)
}

func (p *PG) DeleteTagWithHook(ctx context.Context, name string, hook TransactionHook) (int, error) {
	needle, _ := json.Marshal([]string{name})
	changed := 0
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Ctx(ctx).Exec(`
		UPDATE nav_links
		SET tags = (
			SELECT COALESCE(jsonb_agg(tag), '[]'::jsonb)
			FROM jsonb_array_elements_text(nav_links.tags) AS tag
			WHERE tag <> ?
		), updated_at = NOW()
		WHERE tags @> ?::jsonb`, name, string(needle))
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		changed = int(affected)
		return runTransactionHook(ctx, tx, hook)
	})
	return changed, gerror.Wrap(err, "delete navigation tag")
}

func (p *PG) GroupBelongsToCategory(ctx context.Context, groupID, categoryID string) (bool, error) {
	count, err := p.db.Model(tGroups).Ctx(ctx).Where("id", groupID).Where("category_id", categoryID).Count()
	return count > 0, gerror.Wrap(err, "validate navigation group")
}

func (p *PG) InsertCategory(ctx context.Context, category *model.Category) error {
	return p.InsertCategoryWithHook(ctx, category, nil)
}

func (p *PG) InsertCategoryWithHook(ctx context.Context, category *model.Category, hook TransactionHook) error {
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(tCategories).Ctx(ctx).Data(categoryInsertMutation{ID: category.ID, Title: category.Title, Description: category.Description, Icon: category.Icon, SortOrder: category.SortOrder}).Insert(); err != nil {
			return err
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return gerror.Wrap(err, "insert navigation category")
}

func (p *PG) UpdateCategory(ctx context.Context, category *model.Category) (bool, error) {
	return p.UpdateCategoryWithHook(ctx, category, nil)
}

func (p *PG) UpdateCategoryWithHook(ctx context.Context, category *model.Category, hook TransactionHook) (bool, error) {
	updated := false
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(tCategories).Ctx(ctx).Where("id", category.ID).Data(categoryData(category)).Update()
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		updated = changed > 0
		if !updated {
			return nil
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return updated, gerror.Wrap(err, "update navigation category")
}

func (p *PG) DeleteCategory(ctx context.Context, id string) (bool, error) {
	return p.DeleteCategoryWithHook(ctx, id, nil)
}

func (p *PG) DeleteCategoryWithHook(ctx context.Context, id string, hook TransactionHook) (bool, error) {
	deleted := false
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		count, err := tx.Model(tGroups).Ctx(ctx).Where("category_id", id).Count()
		if err != nil || count > 0 {
			return err
		}
		result, err := tx.Model(tCategories).Ctx(ctx).Where("id", id).Delete()
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		deleted = changed > 0
		if !deleted {
			return nil
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return deleted, gerror.Wrap(err, "delete navigation category")
}

func (p *PG) InsertGroup(ctx context.Context, group *model.Group) error {
	return p.InsertGroupWithHook(ctx, group, nil)
}

func (p *PG) InsertGroupWithHook(ctx context.Context, group *model.Group, hook TransactionHook) error {
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(tGroups).Ctx(ctx).Data(groupInsertMutation{ID: group.ID, CategoryID: group.CategoryID, Title: group.Title, Description: group.Description, SortOrder: group.SortOrder}).Insert(); err != nil {
			return err
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return gerror.Wrap(err, "insert navigation group")
}

func (p *PG) UpdateGroup(ctx context.Context, group *model.Group) (bool, error) {
	return p.UpdateGroupWithHook(ctx, group, nil)
}

func (p *PG) UpdateGroupWithHook(ctx context.Context, group *model.Group, hook TransactionHook) (bool, error) {
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, updateErr := tx.Model(tGroups).Ctx(ctx).Where("id", group.ID).Data(groupData(group)).Update()
		if updateErr != nil {
			return updateErr
		}
		changed, affectedErr := result.RowsAffected()
		if affectedErr != nil {
			return affectedErr
		}
		if changed == 0 {
			return gerror.New("navigation group not found")
		}
		_, updateErr = tx.Model(tLinks).Ctx(ctx).Where("group_id", group.ID).Data(struct {
			CategoryID string `orm:"category_id"`
		}{CategoryID: group.CategoryID}).Update()
		if updateErr != nil {
			return updateErr
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return err == nil, gerror.Wrap(err, "update navigation group")
}

func (p *PG) DeleteGroup(ctx context.Context, id string) (bool, error) {
	return p.DeleteGroupWithHook(ctx, id, nil)
}

func (p *PG) DeleteGroupWithHook(ctx context.Context, id string, hook TransactionHook) (bool, error) {
	deleted := false
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		count, err := tx.Model(tLinks).Ctx(ctx).Where("group_id", id).Count()
		if err != nil || count > 0 {
			return err
		}
		result, err := tx.Model(tGroups).Ctx(ctx).Where("id", id).Delete()
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		deleted = changed > 0
		if !deleted {
			return nil
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return deleted, gerror.Wrap(err, "delete navigation group")
}

func categoryData(category *model.Category) categoryMutation {
	return categoryMutation{Title: category.Title, Description: category.Description, Icon: category.Icon, SortOrder: category.SortOrder}
}

func groupData(group *model.Group) groupMutation {
	return groupMutation{CategoryID: group.CategoryID, Title: group.Title, Description: group.Description, SortOrder: group.SortOrder}
}
