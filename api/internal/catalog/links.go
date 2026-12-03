package catalog

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"github.com/yueli-official/foundation/go/identifier"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navaudit"
	"github.com/yueli-official/nav/api/internal/navcause"
)

type LinkInput struct {
	SubmittedForReview bool
	ID                 string
	CategoryID         string
	GroupID            string
	Title              string
	URL                string
	Description        string
	Tags               []string
	Keywords           []string
	Kind               string
	Featured           bool
	Status             string
	SortOrder          int
	SubmitterSub       string
}

type AdminLinkPage struct {
	Links  []*model.Link
	Total  int
	Counts map[string]int
	Tags   []*model.Tag
}

func (s *Service) AdminLinks(ctx context.Context, filter dao.LinkFilter) (*AdminLinkPage, error) {
	links, err := s.store.Links(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.store.CountLinks(ctx, filter)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.LinkStatusCounts(ctx, filter)
	if err != nil {
		return nil, err
	}
	tags, err := s.store.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	return &AdminLinkPage{Links: links, Total: total, Counts: counts, Tags: tags}, nil
}

func (s *Service) CreateLink(ctx context.Context, input LinkInput, quota dao.TransactionHook) (*model.Link, error) {
	link, err := s.validate(ctx, input)
	if err != nil {
		return nil, err
	}
	if link.ID == "" {
		link.ID = identifier.MustNew().String()
	}
	exists, err := s.store.LinkExists(ctx, link.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, navcause.Conflict(link.ID)
	}
	audit := s.linkAuditHook(ctx, navigationAction(link.Status), "nav.link", link.ID, linkDigest(link), 0)
	link.SubmittedForReview = input.SubmittedForReview
	if err := s.store.InsertLinkWithHook(ctx, link, dao.ComposeTransactionHooks(quota, audit)); err != nil {
		return nil, err
	}
	created, err := s.store.LinkByID(ctx, link.ID)
	if err != nil {
		return nil, err
	}
	if created != nil {
		s.queuePublishedFavicon(created, true)
		return created, nil
	}
	s.queuePublishedFavicon(link, true)
	return link, nil
}

func (s *Service) Link(ctx context.Context, id string) (*model.Link, error) {
	link, err := s.store.LinkByID(ctx, strings.TrimSpace(id))
	if err != nil {
		return nil, err
	}
	if link == nil {
		return nil, navcause.NotFound(id)
	}
	return link, nil
}

func (s *Service) UpdateLink(ctx context.Context, id string, input LinkInput) (*model.Link, error) {
	input.ID = strings.TrimSpace(id)
	link, err := s.validate(ctx, input)
	if err != nil {
		return nil, err
	}
	var updated bool
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		updated, err = store.UpdateLinkWithHook(
			ctx, link,
			s.linkAuditHook(ctx, navigationAction(link.Status), "nav.link", link.ID, linkDigest(link), 0),
		)
	} else {
		updated, err = s.store.UpdateLink(ctx, link)
	}
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, navcause.NotFound(id)
	}
	current, err := s.store.LinkByID(ctx, link.ID)
	if err != nil {
		return nil, err
	}
	if current != nil {
		s.queuePublishedFavicon(current, true)
		return current, nil
	}
	s.queuePublishedFavicon(link, true)
	return link, nil
}

func (s *Service) DeleteLink(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	var deleted bool
	var err error
	if store, ok := s.store.(auditedStore); ok && s.audit != nil {
		deleted, err = store.DeleteLinkWithHook(
			ctx, id,
			s.linkAuditHook(ctx, navaudit.ActionNavigationDeleted, "nav.link", id, "", 0),
		)
	} else {
		deleted, err = s.store.DeleteLink(ctx, id)
	}
	if err != nil {
		return err
	}
	if !deleted {
		return navcause.NotFound(id)
	}
	return nil
}

type BulkResult struct {
	Changed   int
	FailedIDs []string
	Failures  []BulkLinkFailure
}

type BulkLinkFailure struct {
	ID    string
	Cause error
}

func (s *Service) BulkLinks(ctx context.Context, ids []string, action string) (BulkResult, error) {
	if len(ids) > 100 {
		return BulkResult{}, navcause.Validation("ids", "maximum", map[string]any{"max": 100})
	}
	ids = normalize(ids, max(len(ids), 1))
	if len(ids) == 0 {
		return BulkResult{}, navcause.Validation("ids", "required", nil)
	}
	statuses := map[string]string{"publish": "published", "draft": "draft", "archive": "archived"}
	status, statusAction := statuses[action]
	if action != "delete" && !statusAction {
		return BulkResult{}, navcause.Validation("action", "one_of", map[string]any{"allowed": []string{"publish", "draft", "archive", "delete"}})
	}
	eligible := make([]string, 0, len(ids))
	failed := make([]string, 0)
	failures := make([]BulkLinkFailure, 0)
	for _, id := range ids {
		exists, existsErr := s.store.LinkExists(ctx, id)
		if existsErr != nil {
			return BulkResult{}, existsErr
		}
		if exists {
			eligible = append(eligible, id)
		} else {
			failed = append(failed, id)
			failures = append(failures, BulkLinkFailure{ID: id, Cause: navcause.NotFound(id)})
		}
	}
	if len(eligible) == 0 {
		return BulkResult{FailedIDs: failed, Failures: failures}, nil
	}
	var changed int
	var err error
	if action == "delete" {
		if store, ok := s.store.(auditedStore); ok && s.audit != nil {
			changed, err = store.BulkDeleteLinksWithHook(
				ctx, eligible,
				s.linkAuditHook(ctx, navaudit.ActionNavigationDeleted, "nav.link_batch", identifier.MustNew().String(), "", len(eligible)),
			)
		} else {
			changed, err = s.store.BulkDeleteLinks(ctx, eligible)
		}
	} else {
		if store, ok := s.store.(auditedStore); ok && s.audit != nil {
			changed, err = store.BulkUpdateLinksWithHook(
				ctx, eligible, status,
				s.linkAuditHook(ctx, navigationAction(status), "nav.link_batch", identifier.MustNew().String(), "", len(eligible)),
			)
		} else {
			changed, err = s.store.BulkUpdateLinks(ctx, eligible, status)
		}
	}
	if err != nil {
		return BulkResult{}, err
	}
	for _, id := range eligible {
		exists, existsErr := s.store.LinkExists(ctx, id)
		if existsErr != nil {
			return BulkResult{}, existsErr
		}
		if (action == "delete" && exists) || (action != "delete" && !exists) {
			failed = append(failed, id)
			cause := navcause.NotFound(id)
			if exists {
				cause = navcause.Conflict(id)
			}
			failures = append(failures, BulkLinkFailure{ID: id, Cause: cause})
		}
	}
	return BulkResult{Changed: changed, FailedIDs: failed, Failures: failures}, nil
}

func (s *Service) validate(ctx context.Context, input LinkInput) (*model.Link, error) {
	input.ID = strings.TrimSpace(input.ID)
	input.CategoryID = strings.TrimSpace(input.CategoryID)
	input.GroupID = strings.TrimSpace(input.GroupID)
	input.Title = strings.TrimSpace(input.Title)
	input.URL = strings.TrimSpace(input.URL)
	input.Description = strings.TrimSpace(input.Description)
	input.Kind = strings.TrimSpace(input.Kind)
	input.Status = strings.TrimSpace(input.Status)
	input.SubmitterSub = strings.TrimSpace(input.SubmitterSub)
	if input.Title == "" {
		return nil, navcause.Validation("title", "required", nil)
	}
	if input.URL == "" {
		return nil, navcause.Validation("url", "required", nil)
	}
	if input.Description == "" {
		return nil, navcause.Validation("description", "required", nil)
	}
	parsed, err := url.ParseRequestURI(input.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, navcause.Validation("url", "absolute_http_url", nil)
	}
	if !slices.Contains(allowedKinds, input.Kind) {
		return nil, navcause.Validation("kind", "one_of", map[string]any{"allowed": allowedKinds})
	}
	if input.Status == "" {
		input.Status = "draft"
	}
	if !slices.Contains(allowedStatuses, input.Status) {
		return nil, navcause.Validation("status", "one_of", map[string]any{"allowed": allowedStatuses})
	}
	if input.SortOrder < 0 {
		return nil, navcause.Validation("sortOrder", "minimum", map[string]any{"min": 0})
	}
	validGroup, err := s.store.GroupBelongsToCategory(ctx, input.GroupID, input.CategoryID)
	if err != nil {
		return nil, err
	}
	if !validGroup {
		return nil, navcause.Validation("groupId", "category_mismatch", map[string]any{"categoryId": input.CategoryID})
	}
	return &model.Link{
		ID:           input.ID,
		CategoryID:   input.CategoryID,
		GroupID:      input.GroupID,
		Title:        input.Title,
		URL:          input.URL,
		Description:  input.Description,
		Tags:         normalize(input.Tags, 6),
		Keywords:     normalize(input.Keywords, 12),
		Kind:         input.Kind,
		Featured:     input.Featured,
		Status:       input.Status,
		SortOrder:    input.SortOrder,
		SubmitterSub: input.SubmitterSub,
	}, nil
}

func normalize(values []string, limit int) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, min(len(values), limit))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
		if len(out) == limit {
			break
		}
	}
	return out
}
