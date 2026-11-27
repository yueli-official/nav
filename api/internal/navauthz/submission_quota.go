package navauthz

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/yueli-official/foundation/go/authorization"
)

// submissionAdministrator determines the account's posting tier after the request
// passes its own submission permission check. It does not authorize other operations.
func (service *Service) SubmissionAdministrator(ctx context.Context) (bool, error) {
	if service == nil || service.runtime == nil {
		return false, fmt.Errorf("submission authorization is unavailable")
	}
	subject := service.Subject(ctx)
	if subject.Kind != authorization.SubjectUser {
		return false, nil
	}
	decision, err := service.runtime.Decide(ctx, authorization.DecisionRequest{
		Subject: subject, Capability: authorization.CapabilityManage, ScopeID: RootScopeID,
	})
	return decision.Allowed, err
}

func (service *Service) ConsumeSubmissionQuota(ctx context.Context, actor string, limit int) (bool, error) {
	if service == nil || service.db == nil {
		return false, fmt.Errorf("submission quota database is unavailable")
	}
	var allowed bool
	err := service.db.QueryRowContext(ctx, "SELECT consume_submission_quota($1, $2)", actor, limit).Scan(&allowed)
	return allowed, err
}

type SubmissionPolicy struct {
	Mode            string `json:"mode"`
	GuestDailyLimit int    `json:"guestDailyLimit"`
	UserDailyLimit  int    `json:"userDailyLimit"`
	AdminDailyLimit int    `json:"adminDailyLimit"`
	Revision        int64  `json:"revision"`
}

func (policy SubmissionPolicy) Valid() bool {
	return (policy.Mode == "guest" || policy.Mode == "user" || policy.Mode == "admin") &&
		policy.GuestDailyLimit >= 1 && policy.GuestDailyLimit <= 1000 &&
		policy.UserDailyLimit >= 1 && policy.UserDailyLimit <= 1000 &&
		policy.AdminDailyLimit >= 1 && policy.AdminDailyLimit <= 9999 && policy.Revision >= 1
}

func (policy SubmissionPolicy) DailyLimit(guest, administrator bool) int {
	switch {
	case guest && policy.Mode == "guest":
		return policy.GuestDailyLimit
	case administrator:
		return policy.AdminDailyLimit
	case !guest && policy.Mode != "admin":
		return policy.UserDailyLimit
	default:
		return 0
	}
}

func (service *Service) SubmissionPolicy(ctx context.Context) (SubmissionPolicy, error) {
	var policy SubmissionPolicy
	if service == nil || service.db == nil {
		return policy, errors.New("submission policy database is unavailable")
	}
	err := service.db.QueryRowContext(ctx, `SELECT mode, guest_daily_limit, user_daily_limit, admin_daily_limit, revision
 FROM nav_submission_policy WHERE singleton`).Scan(&policy.Mode, &policy.GuestDailyLimit, &policy.UserDailyLimit, &policy.AdminDailyLimit, &policy.Revision)
	return policy, err
}

var ErrSubmissionPolicyConflict = errors.New("submission policy revision conflict")

func (service *Service) SaveSubmissionPolicy(ctx context.Context, policy SubmissionPolicy) (SubmissionPolicy, error) {
	if service == nil || service.db == nil {
		return policy, errors.New("submission policy database is unavailable")
	}
	err := service.db.QueryRowContext(ctx, `UPDATE nav_submission_policy
 SET mode=$1, guest_daily_limit=$2, user_daily_limit=$3, admin_daily_limit=$4, revision=revision+1
 WHERE singleton AND revision=$5 RETURNING revision`,
		policy.Mode, policy.GuestDailyLimit, policy.UserDailyLimit, policy.AdminDailyLimit, policy.Revision).Scan(&policy.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrSubmissionPolicyConflict
	}
	return policy, err
}
