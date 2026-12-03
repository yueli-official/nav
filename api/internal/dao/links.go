package dao

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/yueli-official/nav/api/internal/model"
)

type LinkFilter struct {
	Query                    string
	CategoryID               string
	GroupID                  string
	Status                   string
	Tag                      string
	Health                   string
	Sort                     string
	Direction                string
	Page                     int
	Size                     int
	SubmitterSub             string
	AllowedGroupIDs          []string
	OwnedGroupIDs            []string
	OwnedAll                 bool
	ExcludeHealthCheckExempt bool
}

type linkMutation struct {
	CategoryID   string      `orm:"category_id"`
	GroupID      string      `orm:"group_id"`
	Title        string      `orm:"title"`
	URL          string      `orm:"url"`
	Description  string      `orm:"description"`
	Tags         string      `orm:"tags"`
	Keywords     string      `orm:"keywords"`
	Kind         string      `orm:"kind"`
	Featured     bool        `orm:"featured"`
	Status       string      `orm:"status"`
	SortOrder    int         `orm:"sort_order"`
	SubmitterSub string      `orm:"submitter_sub"`
	UpdatedAt    *gtime.Time `orm:"updated_at,omitempty"`
}

type linkInsertMutation struct {
	SubmittedForReview bool        `orm:"submitted_for_review"`
	ID                 string      `orm:"id"`
	CategoryID         string      `orm:"category_id"`
	GroupID            string      `orm:"group_id"`
	Title              string      `orm:"title"`
	URL                string      `orm:"url"`
	Description        string      `orm:"description"`
	Tags               string      `orm:"tags"`
	Keywords           string      `orm:"keywords"`
	Kind               string      `orm:"kind"`
	Featured           bool        `orm:"featured"`
	Status             string      `orm:"status"`
	SortOrder          int         `orm:"sort_order"`
	SubmitterSub       string      `orm:"submitter_sub"`
	UpdatedAt          *gtime.Time `orm:"updated_at,omitempty"`
}

func (p *PG) Links(ctx context.Context, filter LinkFilter) ([]*model.Link, error) {
	query := p.linkQuery(ctx, filter)
	if filter.Size > 0 {
		page := max(filter.Page, 1)
		query = query.Limit((page-1)*filter.Size, filter.Size)
	}
	var links []*model.Link
	query = query.Order(linkOrder(filter.Sort, filter.Direction))
	err := query.Scan(&links)
	return links, gerror.Wrap(err, "list navigation links")
}

func (p *PG) LinksByIDs(ctx context.Context, ids []string) ([]*model.Link, error) {
	if len(ids) == 0 {
		return []*model.Link{}, nil
	}
	var links []*model.Link
	err := p.db.Model(tLinks).Ctx(ctx).WhereIn("id", ids).OrderAsc("title").Scan(&links)
	return links, gerror.Wrap(err, "list navigation links by ids")
}

func (p *PG) LinkByID(ctx context.Context, id string) (*model.Link, error) {
	record, err := p.db.Model(tLinks).Ctx(ctx).Where("id", id).One()
	if err != nil {
		return nil, gerror.Wrap(err, "get navigation link")
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var link model.Link
	if err := record.Struct(&link); err != nil {
		return nil, gerror.Wrap(err, "scan navigation link")
	}
	return &link, nil
}

func (p *PG) CountLinks(ctx context.Context, filter LinkFilter) (int, error) {
	filter.Page = 0
	filter.Size = 0
	count, err := p.linkFilterQuery(ctx, filter).Count()
	return count, gerror.Wrap(err, "count navigation links")
}

func (p *PG) LinkStatusCounts(ctx context.Context, filter LinkFilter) (map[string]int, error) {
	counts := map[string]int{}
	filter.Status = ""
	filter.Page = 0
	filter.Size = 0
	all, err := p.linkFilterQuery(ctx, filter).Count()
	if err != nil {
		return nil, gerror.Wrap(err, "count all navigation links")
	}
	counts["all"] = all
	for _, status := range []string{"published", "draft", "archived"} {
		filter.Status = status
		count, countErr := p.linkFilterQuery(ctx, filter).Count()
		if countErr != nil {
			return nil, gerror.Wrap(countErr, "count navigation links by status")
		}
		counts[status] = count
	}
	return counts, nil
}

func (p *PG) linkQuery(ctx context.Context, filter LinkFilter) *gdb.Model {
	return p.linkFilterQuery(ctx, filter).
		LeftJoin(tFavicons, tFavicons+".link_id = "+tLinks+".id").
		Fields(
			tLinks+".*",
			"CASE WHEN "+tFavicons+".source_url = "+tLinks+".url THEN COALESCE("+tFavicons+".content_hash, '') ELSE '' END AS favicon_revision",
			"COALESCE("+tFavicons+".source_url, '') AS favicon_source_url",
			tFavicons+".refresh_after AS favicon_refresh_after",
		)
}

func (p *PG) linkFilterQuery(ctx context.Context, filter LinkFilter) *gdb.Model {
	query := p.db.Model(tLinks).Ctx(ctx)
	if filter.Status != "" {
		query = query.Where("status", filter.Status)
	}
	if filter.CategoryID != "" {
		query = query.Where("category_id", filter.CategoryID)
	}
	if filter.GroupID != "" {
		query = query.Where("group_id", filter.GroupID)
	}
	if filter.OwnedAll && strings.TrimSpace(filter.SubmitterSub) != "" {
		query = query.Where("submitter_sub", strings.TrimSpace(filter.SubmitterSub))
	} else if len(filter.AllowedGroupIDs) > 0 || len(filter.OwnedGroupIDs) > 0 {
		parts := make([]string, 0, 2)
		args := make([]any, 0, len(filter.AllowedGroupIDs)+len(filter.OwnedGroupIDs)+1)
		if len(filter.AllowedGroupIDs) > 0 {
			parts = append(parts, "group_id IN ("+queryPlaceholders(len(filter.AllowedGroupIDs))+")")
			for _, id := range filter.AllowedGroupIDs {
				args = append(args, id)
			}
		}
		if len(filter.OwnedGroupIDs) > 0 {
			parts = append(parts, "(group_id IN ("+queryPlaceholders(len(filter.OwnedGroupIDs))+") AND submitter_sub = ?)")
			for _, id := range filter.OwnedGroupIDs {
				args = append(args, id)
			}
			args = append(args, strings.TrimSpace(filter.SubmitterSub))
		}
		query = query.Where("("+strings.Join(parts, " OR ")+")", args...)
	}
	if strings.TrimSpace(filter.Tag) != "" {
		tag, _ := json.Marshal([]string{strings.TrimSpace(filter.Tag)})
		query = query.Where("tags @> ?::jsonb", string(tag))
	}
	if strings.TrimSpace(filter.Query) != "" {
		// TODO(nav-search): the local/prod PG images must expose zhparser before
		// this small admin catalog can move to the platform tsvector + GIN path.
		// Until then, keep the documented development fallback explicit.
		like := "%" + strings.TrimSpace(filter.Query) + "%"
		query = query.Where("(title ILIKE ? OR url ILIKE ? OR description ILIKE ?)", like, like, like)
	}
	if filter.ExcludeHealthCheckExempt {
		query = query.Where("health_check_exempt", false)
	}
	switch filter.Health {
	case "exempt":
		query = query.Where("health_check_exempt", true)
	case "unchecked":
		query = query.Where("health_check_exempt", false).Where("health_status", "unchecked")
	case "healthy", "redirected", "broken", "timeout", "error":
		query = query.Where("health_check_exempt", false).Where("health_status", filter.Health)
	case "issue":
		query = query.Where("health_check_exempt", false).WhereIn("health_status", []string{"redirected", "broken", "timeout", "error"})
	}
	return query
}

func queryPlaceholders(count int) string {
	if count <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", count), ",")
}

func (p *PG) RecordClick(ctx context.Context, id string) (bool, error) {
	result, err := p.db.Model(tLinks).Ctx(ctx).Where("id", id).Where("status", "published").Data(struct {
		ClickCount    any         `orm:"click_count"`
		LastClickedAt *gtime.Time `orm:"last_clicked_at"`
	}{ClickCount: gdb.Raw("click_count + 1"), LastClickedAt: gtime.Now()}).Update()
	if err != nil {
		return false, gerror.Wrap(err, "record navigation link click")
	}
	changed, err := result.RowsAffected()
	return changed > 0, gerror.Wrap(err, "read navigation click result")
}

func (p *PG) LinkExists(ctx context.Context, id string) (bool, error) {
	count, err := p.db.Model(tLinks).Ctx(ctx).Where("id", id).Count()
	return count > 0, gerror.Wrap(err, "check navigation link")
}

func (p *PG) InsertLink(ctx context.Context, link *model.Link) error {
	return p.InsertLinkWithHook(ctx, link, nil)
}

func (p *PG) InsertLinkWithHook(ctx context.Context, link *model.Link, hook TransactionHook) error {
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Model(tLinks).Ctx(ctx).Data(insertMutation(link)).Insert(); err != nil {
			return err
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return gerror.Wrap(err, "insert navigation link")
}

func (p *PG) UpdateLink(ctx context.Context, link *model.Link) (bool, error) {
	return p.UpdateLinkWithHook(ctx, link, nil)
}

func (p *PG) UpdateLinkWithHook(ctx context.Context, link *model.Link, hook TransactionHook) (bool, error) {
	updated := false
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(tLinks).Ctx(ctx).Where("id", link.ID).Data(mutation(link)).Update()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		updated = affected > 0
		if !updated {
			return nil
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return updated, gerror.Wrap(err, "update navigation link")
}

func (p *PG) DeleteLink(ctx context.Context, id string) (bool, error) {
	return p.DeleteLinkWithHook(ctx, id, nil)
}

func (p *PG) DeleteLinkWithHook(ctx context.Context, id string, hook TransactionHook) (bool, error) {
	deleted := false
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(tLinks).Ctx(ctx).Where("id", id).Delete()
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		deleted = affected > 0
		if !deleted {
			return nil
		}
		return runTransactionHook(ctx, tx, hook)
	})
	return deleted, gerror.Wrap(err, "delete navigation link")
}

func (p *PG) BulkUpdateLinks(ctx context.Context, ids []string, status string) (int, error) {
	return p.BulkUpdateLinksWithHook(ctx, ids, status, nil)
}

func (p *PG) BulkUpdateLinksWithHook(ctx context.Context, ids []string, status string, hook TransactionHook) (int, error) {
	changed := 0
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(tLinks).Ctx(ctx).WhereIn("id", ids).Data(linkStatusMutation{Status: status, UpdatedAt: gtime.Now()}).Update()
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
	return changed, gerror.Wrap(err, "bulk update navigation links")
}

func (p *PG) BulkDeleteLinks(ctx context.Context, ids []string) (int, error) {
	return p.BulkDeleteLinksWithHook(ctx, ids, nil)
}

func (p *PG) BulkDeleteLinksWithHook(ctx context.Context, ids []string, hook TransactionHook) (int, error) {
	changed := 0
	err := p.db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := tx.Model(tLinks).Ctx(ctx).WhereIn("id", ids).Delete()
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
	return changed, gerror.Wrap(err, "bulk delete navigation links")
}

type linkStatusMutation struct {
	Status    string      `orm:"status"`
	UpdatedAt *gtime.Time `orm:"updated_at"`
}

func linkOrder(sort, direction string) string {
	orderDirection := "ASC"
	if direction == "desc" {
		orderDirection = "DESC"
	}
	switch sort {
	case "popular":
		return "click_count DESC, featured DESC, title ASC, id ASC"
	case "health":
		return "last_checked_at ASC, title ASC, id ASC"
	case "updated":
		return "updated_at " + orderDirection + ", title ASC, id ASC"
	case "title":
		return "title " + orderDirection + ", id ASC"
	case "published":
		return "published_at " + orderDirection + " NULLS LAST, title ASC, id ASC"
	default:
		return "featured DESC, sort_order " + orderDirection + ", title " + orderDirection + ", id ASC"
	}
}
