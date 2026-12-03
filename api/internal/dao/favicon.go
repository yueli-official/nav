package dao

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/yueli-official/nav/api/internal/model"
)

type faviconMutation struct {
	LinkID        string      `orm:"link_id"`
	SourceURL     string      `orm:"source_url"`
	Content       []byte      `orm:"content"`
	ContentType   string      `orm:"content_type"`
	ContentHash   string      `orm:"content_hash"`
	FetchedAt     *gtime.Time `orm:"fetched_at"`
	RefreshAfter  *gtime.Time `orm:"refresh_after"`
	LastAttemptAt *gtime.Time `orm:"last_attempt_at"`
	LastError     string      `orm:"last_error"`
}

func (p *PG) FaviconByLinkID(ctx context.Context, id string) (*model.FaviconCache, error) {
	record, err := p.db.Model(tFavicons).Ctx(ctx).Where("link_id", id).One()
	if err != nil {
		return nil, gerror.Wrap(err, "get navigation favicon cache")
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var favicon model.FaviconCache
	if err := record.Struct(&favicon); err != nil {
		return nil, gerror.Wrap(err, "scan navigation favicon cache")
	}
	return &favicon, nil
}

func (p *PG) UpsertFavicon(ctx context.Context, favicon *model.FaviconCache) error {
	data := faviconMutation{
		LinkID: favicon.LinkID, SourceURL: favicon.SourceURL,
		Content: favicon.Content, ContentType: favicon.ContentType, ContentHash: favicon.ContentHash,
		FetchedAt: favicon.FetchedAt, RefreshAfter: favicon.RefreshAfter,
		LastAttemptAt: favicon.LastAttemptAt, LastError: favicon.LastError,
	}
	_, err := p.db.Model(tFavicons).Ctx(ctx).Data(data).OnConflict("link_id").Save()
	return gerror.Wrap(err, "save navigation favicon cache")
}
