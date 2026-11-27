package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/yueli-official/nav/api/internal/navauthz"
)

type GetSubmissionPolicyReq struct {
	g.Meta `path:"/api/v1/nav/submission-policy" method:"GET" tags:"Nav" summary:"Read the navigation submission policy"`
}

type GetSubmissionPolicyRes struct {
	Policy navauthz.SubmissionPolicy `json:"policy"`
}

type UpdateSubmissionPolicyReq struct {
	g.Meta `path:"/api/v1/admin/nav/submission-policy" method:"PUT" tags:"Admin Nav" summary:"Update the navigation submission policy"`
	navauthz.SubmissionPolicy
}

type UpdateSubmissionPolicyRes struct {
	Policy navauthz.SubmissionPolicy `json:"policy"`
}

type SubmitLinkReq struct {
	g.Meta      `path:"/api/v1/nav/submissions" method:"POST" tags:"Nav" summary:"Suggest a link for moderation"`
	GroupID     string `json:"groupId" v:"required"`
	Title       string `json:"title" v:"required|length:1,200"`
	URL         string `json:"url" v:"required|length:1,2048"`
	Description string `json:"description" v:"required|length:1,500"`
}

type SubmitLinkRes struct {
	g.Meta `status:"201"`
	ID     string `json:"id"`
}
