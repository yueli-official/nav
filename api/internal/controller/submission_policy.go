package controller

import (
	"context"
	"errors"
	"net/http"

	foundationauth "github.com/yueli-official/foundation/go/auth"
	"github.com/yueli-official/foundation/go/authorization"
	"github.com/yueli-official/foundation/go/problem"
	v1 "github.com/yueli-official/nav/api/api/v1"
	"github.com/yueli-official/nav/api/internal/catalog"
	"github.com/yueli-official/nav/api/internal/navauthz"
	"github.com/yueli-official/nav/api/internal/naverr"
)

func (c *Public) GetSubmissionPolicy(ctx context.Context, _ *v1.GetSubmissionPolicyReq) (*v1.GetSubmissionPolicyRes, error) {
	policy, err := authorizationService(ctx).SubmissionPolicy(ctx)
	if err != nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	return &v1.GetSubmissionPolicyRes{Policy: policy}, nil
}

func (c *Admin) UpdateSubmissionPolicy(ctx context.Context, req *v1.UpdateSubmissionPolicyReq) (*v1.UpdateSubmissionPolicyRes, error) {
	if err := requireCapability(ctx, navauthz.CapabilitySettingsManage, navauthz.RootScopeID, authorization.ResourceFacts{}); err != nil {
		return nil, err
	}
	if !req.SubmissionPolicy.Valid() {
		return nil, naverr.Validation("mode", "invalid", nil)
	}
	policy, err := authorizationService(ctx).SaveSubmissionPolicy(ctx, req.SubmissionPolicy)
	if errors.Is(err, navauthz.ErrSubmissionPolicyConflict) {
		return nil, naverr.RevisionConflict()
	}
	if err != nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	return &v1.UpdateSubmissionPolicyRes{Policy: policy}, nil
}

type Submissions struct{ service *catalog.Service }

func NewSubmissions(service *catalog.Service) *Submissions { return &Submissions{service: service} }

func (c *Submissions) SubmitLink(ctx context.Context, req *v1.SubmitLinkReq) (*v1.SubmitLinkRes, error) {
	service := authorizationService(ctx)
	if service == nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	principal, _ := foundationauth.FromContext(ctx)
	if principal == nil || principal.HasScope("guest:claim") {
		return nil, naverr.Forbidden()
	}
	subject := service.Subject(ctx)
	guest := principal.SubjectKind == foundationauth.SubjectGuest && principal.Subject != ""
	actor := subject.ID
	if guest {
		actor = "guest:" + principal.Subject
	} else if subject.Kind != authorization.SubjectUser || actor == "" {
		return nil, naverr.Forbidden()
	}
	policy, err := service.SubmissionPolicy(ctx)
	if err != nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	administrator, err := service.SubmissionAdministrator(ctx)
	if err != nil {
		return nil, naverr.AuthorizationUnavailable()
	}
	group, err := c.service.PublicGroup(ctx, req.GroupID, 1, 1, "default")
	if err != nil {
		return nil, err
	}
	if err := checkSubmissionQuota(ctx, service, actor, policy.DailyLimit(guest, administrator)); err != nil {
		return nil, err
	}
	link, err := c.service.CreateLink(ctx, catalog.LinkInput{
		CategoryID: group.Category.ID, GroupID: group.Group.ID, Title: req.Title,
		URL: req.URL, Description: req.Description, Kind: "reference", Status: "draft", SubmitterSub: actor,
	})
	if err != nil {
		return nil, err
	}
	if err := ensureLinkScope(ctx, link.ID, link.GroupID, link.CategoryID); err != nil {
		return nil, err
	}
	writeResultStatus(ctx, http.StatusCreated)
	return &v1.SubmitLinkRes{ID: link.ID}, nil
}

func checkSubmissionQuota(ctx context.Context, service *navauthz.Service, actor string, limit int) error {
	if limit == 0 {
		return naverr.Forbidden()
	}
	allowed, err := service.ConsumeSubmissionQuota(ctx, actor, limit)
	if err != nil {
		return naverr.AuthorizationUnavailable()
	}
	if allowed {
		return nil
	}
	limited, err := problem.NewError(naverr.DescriptorRateLimited, nil)
	if err != nil {
		return err
	}
	return limited
}
