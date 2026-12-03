package catalog

import (
	"context"
	"slices"
	"strings"

	"github.com/yueli-official/foundation/go/siteprofile"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navcause"
)

func (s *Service) PublicCatalog(ctx context.Context) (*Catalog, error) {
	value, err := s.catalog(ctx, dao.LinkFilter{Status: StatusPublished})
	if err == nil {
		s.queueStaleFavicons(value.Links)
	}
	return value, err
}

func (s *Service) PublicGroup(ctx context.Context, groupID string, page, size int, sort string) (*GroupPage, error) {
	groupID = strings.TrimSpace(groupID)
	groups, err := s.store.Groups(ctx)
	if err != nil {
		return nil, err
	}
	groupIndex := slices.IndexFunc(groups, func(group *model.Group) bool { return group.ID == groupID })
	if groupIndex < 0 {
		return nil, navcause.NotFound(groupID)
	}
	group := groups[groupIndex]
	categories, err := s.store.Categories(ctx)
	if err != nil {
		return nil, err
	}
	categoryIndex := slices.IndexFunc(categories, func(category *model.Category) bool { return category.ID == group.CategoryID })
	if categoryIndex < 0 {
		return nil, navcause.NotFound(group.CategoryID)
	}
	page, size = max(page, 1), min(max(size, 1), 60)
	filter := dao.LinkFilter{GroupID: groupID, Status: StatusPublished, Page: page, Size: size, Sort: sort}
	links, err := s.store.Links(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.store.CountLinks(ctx, filter)
	if err != nil {
		return nil, err
	}
	settings, err := s.PublicSite(ctx)
	if err != nil {
		return nil, err
	}
	return &GroupPage{
		Site:     settings,
		Category: categories[categoryIndex], Group: group, Links: links, Total: total, Page: page, Size: size,
	}, nil
}

func (s *Service) RecordClick(ctx context.Context, id string) (bool, error) {
	recorded, err := s.store.RecordClick(ctx, strings.TrimSpace(id))
	if err != nil {
		return false, err
	}
	if !recorded {
		return false, navcause.NotFound(id)
	}
	return true, nil
}

func (s *Service) catalog(ctx context.Context, filter dao.LinkFilter) (*Catalog, error) {
	categories, err := s.store.Categories(ctx)
	if err != nil {
		return nil, err
	}
	groups, err := s.store.Groups(ctx)
	if err != nil {
		return nil, err
	}
	links, err := s.store.Links(ctx, filter)
	if err != nil {
		return nil, err
	}
	settings, settingsErr := s.PublicSite(ctx)
	if settingsErr != nil {
		return nil, settingsErr
	}
	return &Catalog{Site: settings, Categories: categories, Groups: groups, Links: links}, nil
}

func siteFromSnapshot(snapshot siteprofile.Snapshot, settings model.SiteSettings) Site {
	runtimeRevision := settings.RuntimeRevision
	return Site{
		BrandImageURLs: snapshot.Profile.Branding.BrandImageURLs,
		Revision:       uint64(snapshot.Revision), RuntimeRevision: runtimeRevision,
		ETag: consumerETag(snapshot.ETag, runtimeRevision, settings.SearchPlaceholder),
		Name: snapshot.Profile.Identity.Name, Title: snapshot.Profile.Identity.Tagline,
		Description: snapshot.Profile.Identity.Description, SearchPlaceholder: settings.SearchPlaceholder,
		FooterTagline: snapshot.Profile.Footer.Tagline,
	}
}
