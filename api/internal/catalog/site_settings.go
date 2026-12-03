package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/yueli-official/foundation/go/audit"
	"github.com/yueli-official/foundation/go/identifier"
	"github.com/yueli-official/foundation/go/siteprofile"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/navaudit"
	"github.com/yueli-official/nav/api/internal/navcause"
)

type Site struct {
	siteprofile.BrandImageURLs
	Revision          uint64
	RuntimeRevision   uint64
	ETag              string
	Name              string
	Title             string
	Description       string
	SearchPlaceholder string
	FooterTagline     string
}

type AdminSiteSettings struct {
	Snapshot          siteprofile.Snapshot
	Schema            siteprofile.FormSchema
	SearchPlaceholder string
	RuntimeRevision   uint64
	ETag              string
}

func (s *Service) PublicSite(ctx context.Context) (Site, error) {
	if s.profiles == nil {
		return Site{}, errors.New("navigation site profile module is not configured")
	}
	settings, err := s.store.SiteSettings(ctx)
	if err != nil {
		return Site{}, err
	}
	if settings == nil {
		return Site{}, navcause.NotInitialized("site_settings")
	}
	projection, err := s.profiles.PublicAt(ctx)
	if err != nil {
		return Site{}, err
	}
	return siteFromSnapshot(projection.Snapshot, *settings), nil
}

func (s *Service) AdminSiteSettings(ctx context.Context) (AdminSiteSettings, error) {
	if s.profiles == nil {
		return AdminSiteSettings{}, errors.New("navigation site profile module is not configured")
	}
	settings, err := s.store.SiteSettings(ctx)
	if err != nil {
		return AdminSiteSettings{}, err
	}
	if settings == nil {
		return AdminSiteSettings{}, navcause.NotInitialized("site_settings")
	}
	snapshot, err := s.profiles.Get(ctx)
	if err != nil {
		return AdminSiteSettings{}, err
	}
	runtimeRevision := settings.RuntimeRevision
	return AdminSiteSettings{
		Snapshot: snapshot, Schema: s.profiles.Schema(),
		SearchPlaceholder: settings.SearchPlaceholder, RuntimeRevision: runtimeRevision,
		ETag: consumerETag(snapshot.ETag, runtimeRevision, settings.SearchPlaceholder),
	}, nil
}

func (s *Service) SaveAdminSiteSettings(
	ctx context.Context,
	expected siteprofile.Revision,
	expectedRuntimeRevision uint64,
	profile siteprofile.Profile,
	searchPlaceholder string,
) (AdminSiteSettings, error) {
	searchPlaceholder = strings.TrimSpace(searchPlaceholder)
	if searchPlaceholder == "" {
		return AdminSiteSettings{}, navcause.Validation("searchPlaceholder", "required", nil)
	}
	err := s.store.SaveSiteSettingsWithHook(ctx, searchPlaceholder, expectedRuntimeRevision, func(ctx context.Context, tx *sql.Tx) error {
		result, replaceErr := s.profiles.ReplaceTx(ctx, tx, siteprofile.ReplaceCommand{
			ExpectedRevision: expected,
			Profile:          profile,
		})
		if replaceErr != nil {
			return replaceErr
		}
		if s.audit == nil || !result.Changed {
			return nil
		}
		hook := s.audit.Hook(
			ctx, navaudit.ActionSiteProfilePublished, identifier.MustNew().String(),
			audit.Target{Type: "nav.site_profile", ID: "default"},
			navaudit.Evidence{
				Revision: uint64(result.Snapshot.Revision),
				Digest:   string(result.Snapshot.DocumentDigest),
			},
		)
		return hook(ctx, tx)
	})
	if errors.Is(err, dao.ErrSiteSettingsRevisionConflict) {
		return AdminSiteSettings{}, navcause.RevisionConflict()
	}
	if err != nil {
		return AdminSiteSettings{}, mapSiteProfileError(err)
	}
	return s.AdminSiteSettings(ctx)
}

func mapSiteProfileError(err error) error {
	var conflict *siteprofile.RevisionConflictError
	var validation *siteprofile.ValidationError
	switch {
	case errors.As(err, &conflict):
		return &navcause.Cause{Kind: navcause.KindRevisionConflict, Cause: err}
	case errors.As(err, &validation):
		violations := make([]navcause.Violation, 0, len(validation.Diagnostics))
		for _, diagnostic := range validation.Diagnostics {
			path := strings.NewReplacer("[", ".", "]", "").Replace(diagnostic.Path)
			parts := strings.Split(path, ".")
			for i := range parts {
				parts[i] = strings.NewReplacer("~", "~0", "/", "~1").Replace(parts[i])
			}
			pointer := "/profile"
			if path != "" {
				pointer += "/" + strings.Join(parts, "/")
			}
			violations = append(violations, navcause.Violation{Pointer: pointer, Rule: diagnostic.Code})
		}
		if len(violations) == 0 {
			violations = append(violations, navcause.Violation{Pointer: "/profile", Rule: "invalid"})
		}
		return &navcause.Cause{Kind: navcause.KindValidation, Cause: err, Violations: violations}
	default:
		return err
	}
}

func consumerETag(profileETag string, runtimeRevision uint64, searchPlaceholder string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf(
		"%s:%d:%s", profileETag, runtimeRevision, strings.TrimSpace(searchPlaceholder),
	)))
	return fmt.Sprintf(`"nav-settings-r%d-%s"`, runtimeRevision, hex.EncodeToString(sum[:8]))
}
