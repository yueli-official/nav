package main

import (
	"context"
	"github.com/yueli-official/notification/review"
	"net/http"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	foundationauth "github.com/yueli-official/foundation/go/auth"
	"github.com/yueli-official/foundation/go/authorization"
	authorizationpostgres "github.com/yueli-official/foundation/go/authorization/postgres"
	"github.com/yueli-official/foundation/go/traffic/remote"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"

	"github.com/yueli-official/nav/api/internal/appconfig"
	"github.com/yueli-official/nav/api/internal/catalog"
	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/identityclient"
	"github.com/yueli-official/nav/api/internal/navaudit"
	"github.com/yueli-official/nav/api/internal/navauthz"
	"github.com/yueli-official/nav/api/internal/navmember"
	"github.com/yueli-official/nav/api/internal/navprofile"
	"github.com/yueli-official/nav/api/internal/navtraffic"
	"github.com/yueli-official/nav/api/internal/runtime"
	"github.com/yueli-official/nav/api/internal/server"
)

func main() {
	if err := runtime.EnableEnvironmentConfig(); err != nil {
		panic(err)
	}
	ctx := gctx.New()
	shutdown, err := runtime.StartTelemetry(ctx, "nav-api")
	if err != nil {
		panic(err)
	}
	defer runtime.ShutdownTelemetry(shutdown)

	httpServer := g.Server()
	if runtime.OpenAPIRequested() {
		openAPICatalog := catalog.New(nil)
		openAPICatalog.SetSiteProfile(navprofile.NewMemory())
		server.Configure(httpServer, server.Deps{Catalog: openAPICatalog, Traffic: &navtraffic.Service{}})
		if handled, exportErr := runtime.ExportOpenAPIIfRequested(httpServer); handled {
			if exportErr != nil {
				panic(exportErr)
			}
			return
		}
	}

	service := catalog.New(dao.NewPG(g.DB()))
	profileDB, err := runtime.OpenDefaultPostgres(ctx)
	if err != nil {
		panic(err)
	}
	defer profileDB.Close()
	trafficCatalog := navtraffic.Catalog()
	trafficStore, err := remote.FromEnvironment(trafficCatalog)
	if err != nil {
		panic(err)
	}
	auditJournal, err := navaudit.New(ctx, profileDB, appconfig.SiteSlug(ctx))
	if err != nil {
		panic(err)
	}
	service.SetAudit(auditJournal)
	profiles, err := navprofile.NewPostgres(profileDB)
	if err != nil {
		panic(err)
	}
	service.SetSiteProfile(profiles)
	if _, err := service.PublicSite(ctx); err != nil {
		panic(err)
	}
	definition, err := authorization.Compile(navauthz.Definition())
	if err != nil {
		panic(err)
	}
	bootstrapSubs := appconfig.BootstrapAdministratorSubs(ctx)
	protected := make([]authorization.SubjectRef, 0, len(bootstrapSubs))
	for _, sub := range bootstrapSubs {
		if sub != "" {
			protected = append(protected, authorization.SubjectRef{Kind: authorization.SubjectUser, ID: sub})
		}
	}
	authz, err := authorizationpostgres.New(ctx, definition, authorizationpostgres.Options{
		DB: profileDB, InstanceKey: "nav:" + appconfig.SiteSlug(ctx),
		Memory: authorization.MemoryOptions{
			RootScopeID: navauthz.RootScopeID, ProtectedSubjects: protected,
			Constraints: navauthz.ConstraintEvaluators(),
			Predicates:  navauthz.PredicateEvaluators(),
		},
	})
	if err != nil {
		panic(err)
	}
	if authz.InstanceWasCreated() && len(protected) == 0 {
		panic("nav authorization bootstrap requires at least one administrator subject")
	}
	if err := navauthz.SyncResourceScopes(ctx, profileDB, authz); err != nil {
		panic(err)
	}
	authorizationService := navauthz.New(authz, profileDB)
	reviewQueue, err := review.New(profileDB, authz, "nav", "nav:"+appconfig.SiteSlug(ctx))
	if err != nil {
		panic(err)
	}
	membershipService := navmember.New(profileDB, identityclient.NewHTTP(
		appconfig.IdentityBaseURL(ctx),
		runtime.TelemetryHTTPClient(&http.Client{Timeout: 2 * time.Second}),
	))
	jwks := appconfig.LoadJWKS(ctx)
	verifier, err := runtime.NewRemoteVerifier(runtime.RemoteVerifierConfig{
		JWKSURL: jwks.URL, Issuer: jwks.Issuer, Audience: jwks.Audience,
		AllowLoopbackHTTP: jwks.AllowLoopbackHTTP,
	})
	if err != nil {
		panic(err)
	}
	personalToken := appconfig.LoadPersonalToken(ctx)
	var personalVerifier *foundationauth.PersonalTokenVerifier
	if personalToken.SiteID != "" {
		if personalToken.VerifyURL == "" {
			panic("nav.personalToken.verifyUrl is required when Nav PAT is enabled")
		}
		personalVerifier, err = foundationauth.NewPersonalTokenVerifier(
			personalToken.VerifyURL,
			personalToken.SiteID,
			nil,
			foundationauth.PersonalTransportOptions{AllowHTTP: personalToken.AllowHTTP},
		)
		if err != nil {
			panic(err)
		}
	}

	server.Configure(httpServer, server.Deps{ReviewQueue: reviewQueue,
		Verifier: verifier, PersonalVerifier: personalVerifier, PersonalSite: personalToken.SiteID,
		Catalog: service, Traffic: navtraffic.New(trafficStore, trafficCatalog), Authorization: authorizationService, Membership: membershipService,
	})
	if reviewQueue != nil {
		workerCtx, stopWorkers := context.WithCancel(ctx)
		var workers sync.WaitGroup
		defer workers.Wait()
		defer stopWorkers()
		workers.Go(func() { reviewQueue.Run(workerCtx) })
	}
	g.Log().Info(ctx, "nav service starting")
	httpServer.Run()
}
