package dao

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"github.com/yueli-official/nav/api/internal/model"
)

func (p *PG) SiteSettings(ctx context.Context) (*model.SiteSettings, error) {
	record, err := p.db.Model(tSettings).Ctx(ctx).Where("id", 1).One()
	if err != nil {
		return nil, gerror.Wrap(err, "get navigation site settings")
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var settings model.SiteSettings
	if err := record.Struct(&settings); err != nil {
		return nil, gerror.Wrap(err, "scan navigation site settings")
	}
	return &settings, nil
}
