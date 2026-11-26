package controller

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/yueli-official/foundation/go/authorization"
	"github.com/yueli-official/foundation/go/goframe/ratelimit"
	"github.com/yueli-official/foundation/go/identifier"
	"github.com/yueli-official/foundation/go/problem"
	v1 "github.com/yueli-official/nav/api/api/v1"
	"github.com/yueli-official/nav/api/internal/catalog"
	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navauthz"
	"github.com/yueli-official/nav/api/internal/naverr"
)

var submissionFrequency = ratelimit.MustNew(ratelimit.Policy{Limit: 10, Window: 24 * time.Hour})

type Public struct {
	service *catalog.Service
}

func NewPublic(service *catalog.Service) *Public {
	return &Public{service: service}
}

func (c *Public) GetCatalog(ctx context.Context, _ *v1.GetCatalogReq) (*v1.GetCatalogRes, error) {
	value, err := c.service.PublicCatalog(ctx)
	if err != nil {
		return nil, err
	}
	setPublicProfileHeaders(ctx, value.Site.ETag)
	return catalogResponse(value), nil
}

func (c *Public) GetGroup(ctx context.Context, req *v1.GetGroupReq) (*v1.GetGroupRes, error) {
	page, err := c.service.PublicGroup(ctx, req.GroupID, req.Page, req.Size, req.Sort)
	if err != nil {
		return nil, err
	}
	setPublicProfileHeaders(ctx, page.Site.ETag)
	items := make([]v1.LinkView, 0, len(page.Links))
	for _, link := range page.Links {
		items = append(items, linkView(link, false))
	}
	category := categoryView(page.Category)
	group := groupView(page.Group)
	group.LinkCount = page.Total
	return &v1.GetGroupRes{
		Site:     siteView(page.Site),
		Category: category, Group: group, Items: items,
		Total: page.Total, Page: page.Page, Size: page.Size,
	}, nil
}

func (c *Public) RecordClick(ctx context.Context, req *v1.RecordClickReq) (*v1.RecordClickRes, error) {
	recorded, err := c.service.RecordClick(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return &v1.RecordClickRes{Recorded: recorded}, nil
}

func (c *Public) GetFavicon(ctx context.Context, req *v1.GetFaviconReq) (*v1.GetFaviconRes, error) {
	data, contentType, err := c.service.Favicon(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	request := ghttp.RequestFromCtx(ctx)
	digest := sha256.Sum256(data)
	revision := fmt.Sprintf("%x", digest)
	etag := `"` + revision + `"`
	request.Response.Header().Set("Content-Type", contentType)
	request.Response.Header().Set("ETag", etag)
	if strings.TrimSpace(req.Version) == revision {
		request.Response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		request.Response.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=86400")
	}
	request.Response.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.TrimSpace(request.Header.Get("If-None-Match")) == etag {
		request.Response.WriteStatus(http.StatusNotModified)
		return nil, nil
	}
	request.Response.Write(data)
	return nil, nil
}

type Admin struct {
	service *catalog.Service
}

func NewAdmin(service *catalog.Service) *Admin {
	return &Admin{service: service}
}

func (c *Admin) AdminListLinks(ctx context.Context, req *v1.AdminListLinksReq) (*v1.AdminListLinksRes, error) {
	service := authorizationService(ctx)
	if service == nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	access, err := service.ManageLinkFilter(ctx)
	if err != nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	if !access.All && !access.OwnedAll && len(access.UnrestrictedGroups) == 0 && len(access.OwnedGroups) == 0 {
		return nil, naverr.Forbidden()
	}
	page, err := c.service.AdminLinks(ctx, dao.LinkFilter{
		Query: req.Q, CategoryID: req.CategoryID, GroupID: req.GroupID, Status: req.Status,
		Tag: req.Tag, Sort: req.Sort, Direction: req.Direction, Page: req.Page, Size: req.Size,
		SubmitterSub: access.SubjectID, AllowedGroupIDs: access.UnrestrictedGroups,
		OwnedGroupIDs: access.OwnedGroups, OwnedAll: access.OwnedAll,
	})
	if err != nil {
		return nil, err
	}
	structure, err := c.service.AdminStructure(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]v1.LinkView, 0, len(page.Links))
	for _, link := range page.Links {
		views = append(views, linkView(link, true))
	}
	tags := make([]v1.TagView, 0, len(page.Tags))
	for _, tag := range page.Tags {
		tags = append(tags, v1.TagView{Name: tag.Name, LinkCount: tag.LinkCount})
	}
	return &v1.AdminListLinksRes{
		Links: views, Categories: categoryViews(structure, false), Tags: tags,
		Counts: v1.LifecycleCountsView{All: page.Counts["all"], Published: page.Counts["published"], Draft: page.Counts["draft"], Archived: page.Counts["archived"]},
		Total:  page.Total, Page: req.Page, Size: req.Size,
	}, nil
}

func (c *Admin) AdminListChecks(ctx context.Context, req *v1.AdminListChecksReq) (*v1.AdminListChecksRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityHealthCheckRun, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	page, err := c.service.AdminChecks(ctx, dao.LinkFilter{Query: req.Q, Health: req.Health, Page: req.Page, Size: req.Size})
	if err != nil {
		return nil, err
	}
	links := make([]v1.LinkView, 0, len(page.Links))
	for _, link := range page.Links {
		links = append(links, linkView(link, true))
	}
	return &v1.AdminListChecksRes{
		Links: links,
		Counts: v1.HealthCountsView{
			All: page.Counts["all"], Unchecked: page.Counts["unchecked"], Healthy: page.Counts["healthy"],
			Redirected: page.Counts["redirected"], Broken: page.Counts["broken"],
			Timeout: page.Counts["timeout"], Error: page.Counts["error"], Exempt: page.Counts["exempt"],
		},
		Total: page.Total, CheckableTotal: page.CheckableTotal, Page: req.Page, Size: req.Size,
	}, nil
}

func (c *Admin) AdminRunChecks(ctx context.Context, req *v1.AdminRunChecksReq) (*v1.AdminRunChecksRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityHealthCheckRun, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	var (
		job    catalog.CheckJob
		reused bool
		err    error
	)
	if req.Scope == "filtered" {
		job, reused, err = c.service.StartFilteredCheckJob(ctx, dao.LinkFilter{Query: req.Q, Health: req.Health})
	} else {
		job, reused, err = c.service.StartSelectedCheckJob(ctx, req.IDs)
	}
	if err != nil {
		return nil, err
	}
	g.RequestFromCtx(ctx).Response.Header().Set("Location", "/api/v1/admin/nav/checks/jobs/"+job.ID)
	g.RequestFromCtx(ctx).Response.WriteHeader(http.StatusAccepted)
	return &v1.AdminRunChecksRes{CheckJobView: checkJobView(job), Reused: reused}, nil
}

func (c *Admin) AdminGetCheckJob(ctx context.Context, req *v1.AdminGetCheckJobReq) (*v1.AdminGetCheckJobRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityHealthCheckRun, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	job, err := c.service.CheckJob(req.JobID)
	if err != nil {
		return nil, err
	}
	return &v1.AdminGetCheckJobRes{CheckJobView: checkJobView(job)}, nil
}

func (c *Admin) AdminSetCheckExemption(ctx context.Context, req *v1.AdminSetCheckExemptionReq) (*v1.AdminSetCheckExemptionRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityHealthCheckRun, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	if req.Exempt == nil {
		return nil, naverr.Validation("exempt", "required", nil)
	}
	link, err := c.service.SetHealthCheckExemption(ctx, req.ID, *req.Exempt)
	if err != nil {
		return nil, err
	}
	return &v1.AdminSetCheckExemptionRes{Link: linkView(link, true)}, nil
}

func (c *Admin) AdminBulkLinks(ctx context.Context, req *v1.AdminBulkLinksReq) (*v1.AdminBulkLinksRes, error) {
	eligible := make([]string, 0, len(req.IDs))
	failed := make([]string, 0)
	failures := make([]v1.AdminBulkLinkFailure, 0)
	trace := identifier.MustNew().String()
	if r := ghttp.RequestFromCtx(ctx); r != nil {
		trace = r.Response.Header().Get("X-Trace-Id")
	}
	addFailure := func(id string, cause error) error {
		value, ok, err := problem.FromError(naverr.MapCause(cause), trace)
		if err != nil {
			return err
		}
		if !ok {
			return cause
		}
		failed = append(failed, id)
		failures = append(failures, v1.AdminBulkLinkFailure{ID: id, Failure: value})
		return nil
	}
	for _, id := range req.IDs {
		link, err := c.service.Link(ctx, id)
		if err != nil {
			if err := addFailure(id, err); err != nil {
				return nil, err
			}
			continue
		}
		if err := ensureLinkScope(ctx, link.ID, link.GroupID, link.CategoryID); err != nil {
			return nil, err
		}
		if err := requireCapability(
			ctx, navauthz.CapabilityLinkModerate, navauthz.LinkScopeID(link.ID),
			navauthz.LinkResource(link.ID, link.SubmitterSub),
		); err != nil {
			if err := addFailure(id, err); err != nil {
				return nil, err
			}
			continue
		}
		eligible = append(eligible, id)
	}
	if len(eligible) == 0 {
		return &v1.AdminBulkLinksRes{FailedIDs: failed, Failures: failures}, nil
	}
	result, err := c.service.BulkLinks(ctx, eligible, req.Action)
	if err != nil {
		return nil, err
	}
	for _, failure := range result.Failures {
		if err := addFailure(failure.ID, failure.Cause); err != nil {
			return nil, err
		}
	}
	return &v1.AdminBulkLinksRes{Changed: result.Changed, FailedIDs: failed, Failures: failures}, nil
}

func (c *Admin) AdminListStructure(ctx context.Context, _ *v1.AdminListStructureReq) (*v1.AdminListStructureRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	structure, err := c.service.AdminStructure(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.AdminListStructureRes{Categories: categoryViews(structure, false)}, nil
}

func (c *Admin) AdminCreateCategory(ctx context.Context, req *v1.AdminCreateCategoryReq) (*v1.AdminCreateCategoryRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	category, err := c.service.CreateCategory(ctx, categoryInput(req.CategoryInput))
	if err != nil {
		return nil, err
	}
	if err := ensureCategoryScope(ctx, category.ID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusCreated)
	return &v1.AdminCreateCategoryRes{Category: categoryView(category)}, nil
}

func (c *Admin) AdminUpdateCategory(ctx context.Context, req *v1.AdminUpdateCategoryReq) (*v1.AdminUpdateCategoryRes, error) {
	if err := ensureCategoryScope(ctx, req.ID); err != nil {
		return nil, err
	}
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.CategoryScopeID(req.ID), authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	category, err := c.service.UpdateCategory(ctx, req.ID, categoryInput(req.CategoryInput))
	if err != nil {
		return nil, err
	}
	return &v1.AdminUpdateCategoryRes{Category: categoryView(category)}, nil
}

func (c *Admin) AdminDeleteCategory(ctx context.Context, req *v1.AdminDeleteCategoryReq) (*v1.AdminDeleteCategoryRes, error) {
	if err := ensureCategoryScope(ctx, req.ID); err != nil {
		return nil, err
	}
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.CategoryScopeID(req.ID), authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	if err := c.service.DeleteCategory(ctx, req.ID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusNoContent)
	return &v1.AdminDeleteCategoryRes{}, nil
}

func (c *Admin) AdminCreateGroup(ctx context.Context, req *v1.AdminCreateGroupReq) (*v1.AdminCreateGroupRes, error) {
	if err := ensureCategoryScope(ctx, req.CategoryID); err != nil {
		return nil, err
	}
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.CategoryScopeID(req.CategoryID), authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	group, err := c.service.CreateGroup(ctx, groupInput(req.GroupInput))
	if err != nil {
		return nil, err
	}
	if err := ensureGroupScope(ctx, group.ID, group.CategoryID); err != nil {
		return nil, err
	}
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		request.Response.Header().Set("Location", "/api/v1/nav/groups/"+group.ID)
	}
	writeResultStatus(ctx, http.StatusCreated)
	return &v1.AdminCreateGroupRes{Group: groupView(group)}, nil
}

func (c *Admin) AdminUpdateGroup(ctx context.Context, req *v1.AdminUpdateGroupReq) (*v1.AdminUpdateGroupRes, error) {
	if err := ensureCategoryScope(ctx, req.CategoryID); err != nil {
		return nil, err
	}
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.CategoryScopeID(req.CategoryID), authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	group, err := c.service.UpdateGroup(ctx, req.ID, groupInput(req.GroupInput))
	if err != nil {
		return nil, err
	}
	if err := reparentGroupScope(ctx, group.ID, group.CategoryID); err != nil {
		return nil, err
	}
	return &v1.AdminUpdateGroupRes{Group: groupView(group)}, nil
}

func (c *Admin) AdminDeleteGroup(ctx context.Context, req *v1.AdminDeleteGroupReq) (*v1.AdminDeleteGroupRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	if err := c.service.DeleteGroup(ctx, req.ID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusNoContent)
	return &v1.AdminDeleteGroupRes{}, nil
}

func (c *Admin) AdminListTags(ctx context.Context, req *v1.AdminListTagsReq) (*v1.AdminListTagsRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	tags, err := c.service.Tags(ctx, req.Q)
	if err != nil {
		return nil, err
	}
	views := make([]v1.TagView, 0, len(tags))
	for _, tag := range tags {
		views = append(views, v1.TagView{Name: tag.Name, LinkCount: tag.LinkCount})
	}
	return &v1.AdminListTagsRes{Tags: views}, nil
}

func (c *Admin) AdminRenameTag(ctx context.Context, req *v1.AdminRenameTagReq) (*v1.AdminRenameTagRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	changed, err := c.service.RenameTag(ctx, req.Source, req.Target)
	if err != nil {
		return nil, err
	}
	return &v1.AdminRenameTagRes{Changed: changed}, nil
}

func (c *Admin) AdminDeleteTag(ctx context.Context, req *v1.AdminDeleteTagReq) (*v1.AdminDeleteTagRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilityStructureManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	changed, err := c.service.DeleteTag(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	return &v1.AdminDeleteTagRes{Changed: changed}, nil
}

func (c *Admin) AdminGetSettings(ctx context.Context, _ *v1.AdminGetSettingsReq) (*v1.AdminGetSettingsRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilitySettingsManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	settings, err := c.service.AdminSiteSettings(ctx)
	if err != nil {
		return nil, err
	}
	setAdminProfileHeaders(ctx, settings.ETag)
	return &v1.AdminGetSettingsRes{Settings: adminSiteSettingsView(settings)}, nil
}

func (c *Admin) AdminUpdateSettings(ctx context.Context, req *v1.AdminUpdateSettingsReq) (*v1.AdminUpdateSettingsRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilitySettingsManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	current, err := c.service.AdminSiteSettings(ctx)
	if err != nil {
		return nil, err
	}
	ifMatch := strings.TrimSpace(g.RequestFromCtx(ctx).Header.Get("If-Match"))
	if ifMatch == "" {
		return nil, naverr.PreconditionRequired()
	}
	if ifMatch != current.ETag {
		return nil, naverr.RevisionConflict()
	}
	settings, err := c.service.SaveAdminSiteSettings(
		ctx, current.Snapshot.Revision, current.RuntimeRevision, req.Profile, req.SearchPlaceholder,
	)
	if err != nil {
		return nil, err
	}
	setAdminProfileHeaders(ctx, settings.ETag)
	return &v1.AdminUpdateSettingsRes{Settings: adminSiteSettingsView(settings)}, nil
}

func (c *Admin) AdminCreateLink(ctx context.Context, req *v1.AdminCreateLinkReq) (*v1.AdminCreateLinkRes, error) {
	if err := ensureGroupScope(ctx, req.GroupID, req.CategoryID); err != nil {
		return nil, err
	}
	if err := requireCapability(ctx, navauthz.CapabilityLinkSubmit, navauthz.GroupScopeID(req.GroupID), authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	if (req.Status != "" && req.Status != "draft") || req.Featured {
		if err := requireCapability(ctx, navauthz.CapabilityLinkModerate, navauthz.GroupScopeID(req.GroupID), authorization.ResourceFacts{}); err != nil {
			return nil, err
		}
	}
	value := input(req.LinkInput)
	value.SubmitterSub = authorizationService(ctx).Subject(ctx).ID
	if !authorizationService(ctx).IsAdministrator(ctx) && !submissionFrequency.Evaluate(value.SubmitterSub).Allowed {
		limited, err := problem.NewError(naverr.DescriptorRateLimited, nil)
		if err != nil {
			return nil, err
		}
		return nil, limited
	}
	link, err := c.service.CreateLink(ctx, value)
	if err != nil {
		return nil, err
	}
	if err := ensureLinkScope(ctx, link.ID, link.GroupID, link.CategoryID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusCreated)
	return &v1.AdminCreateLinkRes{Link: linkView(link, true)}, nil
}

func (c *Admin) AdminUpdateLink(ctx context.Context, req *v1.AdminUpdateLinkReq) (*v1.AdminUpdateLinkRes, error) {
	current, err := c.service.Link(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if err := ensureLinkScope(ctx, current.ID, current.GroupID, current.CategoryID); err != nil {
		return nil, err
	}
	resource := navauthz.LinkResource(current.ID, current.SubmitterSub)
	if err := requireCapability(ctx, navauthz.CapabilityLinkUpdate, navauthz.LinkScopeID(current.ID), resource); err != nil {
		return nil, err
	}
	if req.GroupID != current.GroupID {
		if err := ensureGroupScope(ctx, req.GroupID, req.CategoryID); err != nil {
			return nil, err
		}
		if err := requireCapability(ctx, navauthz.CapabilityLinkSubmit, navauthz.GroupScopeID(req.GroupID), authorization.ResourceFacts{}); err != nil {
			return nil, err
		}
	}
	if req.Status != current.Status || req.Featured != current.Featured {
		if err := requireCapability(ctx, navauthz.CapabilityLinkModerate, navauthz.LinkScopeID(current.ID), resource); err != nil {
			return nil, err
		}
	}
	value := input(req.LinkInput)
	value.SubmitterSub = current.SubmitterSub
	link, err := c.service.UpdateLink(ctx, req.ID, value)
	if err != nil {
		return nil, err
	}
	if link.GroupID != current.GroupID {
		if err := reparentLinkScope(ctx, link.ID, link.GroupID, link.CategoryID); err != nil {
			return nil, err
		}
	}
	return &v1.AdminUpdateLinkRes{Link: linkView(link, true)}, nil
}

func (c *Admin) AdminDeleteLink(ctx context.Context, req *v1.AdminDeleteLinkReq) (*v1.AdminDeleteLinkRes, error) {
	link, err := c.service.Link(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if err := ensureLinkScope(ctx, link.ID, link.GroupID, link.CategoryID); err != nil {
		return nil, err
	}
	if err := requireCapability(
		ctx, navauthz.CapabilityLinkModerate, navauthz.LinkScopeID(link.ID),
		navauthz.LinkResource(link.ID, link.SubmitterSub),
	); err != nil {
		return nil, err
	}
	if err := c.service.DeleteLink(ctx, req.ID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusNoContent)
	return &v1.AdminDeleteLinkRes{}, nil
}

func input(value v1.LinkInput) catalog.LinkInput {
	return catalog.LinkInput{
		CategoryID:  value.CategoryID,
		GroupID:     value.GroupID,
		Title:       value.Title,
		URL:         value.URL,
		Description: value.Description,
		Tags:        value.Tags,
		Keywords:    value.Keywords,
		Kind:        value.Kind,
		Featured:    value.Featured,
		Status:      value.Status,
		SortOrder:   value.SortOrder,
	}
}

func catalogResponse(value *catalog.Catalog) *v1.GetCatalogRes {
	return &v1.GetCatalogRes{
		Version: 1,
		Site: v1.SiteView{
			Revision:          value.Site.Revision,
			RuntimeRevision:   value.Site.RuntimeRevision,
			ETag:              value.Site.ETag,
			Name:              value.Site.Name,
			Title:             value.Site.Title,
			Description:       value.Site.Description,
			SearchPlaceholder: value.Site.SearchPlaceholder,
			FooterTagline:     value.Site.FooterTagline,
		},
		Categories: categoryViews(value, true),
		Stats: v1.StatsView{
			CategoryCount: len(value.Categories),
			GroupCount:    len(value.Groups),
			LinkCount:     len(value.Links),
		},
	}
}

func categoryInput(value v1.CategoryInput) model.Category {
	return model.Category{Title: value.Title, Description: value.Description, Icon: value.Icon, SortOrder: value.SortOrder}
}

func groupInput(value v1.GroupInput) model.Group {
	return model.Group{CategoryID: value.CategoryID, Title: value.Title, Description: value.Description, SortOrder: value.SortOrder}
}

func categoryView(category *model.Category) v1.CategoryView {
	return v1.CategoryView{ID: category.ID, Title: category.Title, Description: category.Description, Icon: category.Icon, SortOrder: category.SortOrder, Groups: []v1.GroupView{}}
}

func groupView(group *model.Group) v1.GroupView {
	return v1.GroupView{ID: group.ID, CategoryID: group.CategoryID, Title: group.Title, Description: group.Description, SortOrder: group.SortOrder, Items: []v1.LinkView{}}
}

func siteView(settings catalog.Site) v1.SiteView {
	return v1.SiteView{
		BrandImageURLs: settings.BrandImageURLs,
		Revision:       settings.Revision, ETag: settings.ETag,
		RuntimeRevision: settings.RuntimeRevision,
		Name:            settings.Name, Title: settings.Title, Description: settings.Description,
		SearchPlaceholder: settings.SearchPlaceholder, FooterTagline: settings.FooterTagline,
	}
}

func adminSiteSettingsView(settings catalog.AdminSiteSettings) v1.AdminSiteSettingsView {
	return v1.AdminSiteSettingsView{
		Snapshot: settings.Snapshot, Schema: settings.Schema,
		SearchPlaceholder: settings.SearchPlaceholder,
		RuntimeRevision:   settings.RuntimeRevision, ETag: settings.ETag,
	}
}

func setAdminProfileHeaders(ctx context.Context, etag string) {
	request := g.RequestFromCtx(ctx)
	request.Response.Header().Set("ETag", etag)
	request.Response.Header().Set("Cache-Control", "private, no-store")
}

func setPublicProfileHeaders(ctx context.Context, etag string) {
	request := g.RequestFromCtx(ctx)
	request.Response.Header().Set("ETag", etag)
	request.Response.Header().Set("Cache-Control", "public, no-cache")
}

func categoryViews(value *catalog.Catalog, includeLinks bool) []v1.CategoryView {
	linksByGroup := make(map[string][]v1.LinkView, len(value.Groups))
	linkCountsByGroup := make(map[string]int, len(value.Groups))
	for _, link := range value.Links {
		linkCountsByGroup[link.GroupID]++
		if includeLinks {
			linksByGroup[link.GroupID] = append(linksByGroup[link.GroupID], linkView(link, false))
		}
	}
	groupsByCategory := make(map[string][]v1.GroupView, len(value.Categories))
	for _, category := range value.Categories {
		groupsByCategory[category.ID] = []v1.GroupView{}
	}
	for _, group := range value.Groups {
		items := linksByGroup[group.ID]
		if items == nil {
			items = []v1.LinkView{}
		}
		groupsByCategory[group.CategoryID] = append(groupsByCategory[group.CategoryID], v1.GroupView{
			ID:          group.ID,
			CategoryID:  group.CategoryID,
			Title:       group.Title,
			Description: group.Description,
			SortOrder:   group.SortOrder,
			LinkCount:   linkCountsByGroup[group.ID],
			Items:       items,
		})
	}
	views := make([]v1.CategoryView, 0, len(value.Categories))
	for _, category := range value.Categories {
		views = append(views, v1.CategoryView{
			ID:          category.ID,
			Title:       category.Title,
			Description: category.Description,
			Icon:        category.Icon,
			SortOrder:   category.SortOrder,
			Groups:      groupsByCategory[category.ID],
		})
	}
	return views
}

func linkView(link *model.Link, admin bool) v1.LinkView {
	view := v1.LinkView{
		ID:              link.ID,
		Title:           link.Title,
		URL:             link.URL,
		Description:     link.Description,
		Tags:            link.Tags,
		Keywords:        link.Keywords,
		Kind:            link.Kind,
		Featured:        link.Featured,
		ClickCount:      link.ClickCount,
		FaviconRevision: link.FaviconRevision,
	}
	if link.LastClickedAt != nil {
		view.LastClickedAt = link.LastClickedAt.Time.UTC().Format(time.RFC3339)
	}
	if admin {
		view.CategoryID = link.CategoryID
		view.GroupID = link.GroupID
		view.Status = link.Status
		view.SortOrder = link.SortOrder
		view.HealthStatus = link.HealthStatus
		view.HealthHTTPStatus = link.HealthHTTPStatus
		view.HealthLatencyMS = link.HealthLatencyMS
		view.HealthError = link.HealthError
		view.HealthCheckExempt = link.HealthCheckExempt
		if link.LastCheckedAt != nil {
			view.LastCheckedAt = link.LastCheckedAt.Time.UTC().Format(time.RFC3339)
		}
		if link.CreatedAt != nil {
			view.CreatedAt = link.CreatedAt.Time.UTC().Format(time.RFC3339)
		}
		if link.PublishedAt != nil {
			view.PublishedAt = link.PublishedAt.Time.UTC().Format(time.RFC3339)
		}
		if link.UpdatedAt != nil {
			view.UpdatedAt = link.UpdatedAt.Time.UTC().Format(time.RFC3339)
		}
	}
	return view
}

func checkJobView(job catalog.CheckJob) v1.CheckJobView {
	view := v1.CheckJobView{
		ID: job.ID, Scope: job.Scope, Status: job.Status,
		Total: job.Total, Completed: job.Completed,
		StartedAt: job.StartedAt.UTC().Format(time.RFC3339), Error: job.Error,
	}
	if job.FinishedAt != nil {
		view.FinishedAt = job.FinishedAt.UTC().Format(time.RFC3339)
	}
	return view
}

func writeResultStatus(ctx context.Context, status int) {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		request.Response.WriteHeader(status)
	}
}
