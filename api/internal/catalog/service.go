package catalog

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navaudit"
	"github.com/yueli-official/nav/api/internal/navprofile"
)

const StatusPublished = "published"

var allowedKinds = []string{"official", "tool", "community", "learning", "resource", "reference", "research"}

var allowedStatuses = []string{StatusPublished, "draft", "archived"}

type Store interface {
	Categories(context.Context) ([]*model.Category, error)
	Groups(context.Context) ([]*model.Group, error)
	Links(context.Context, dao.LinkFilter) ([]*model.Link, error)
	LinksByIDs(context.Context, []string) ([]*model.Link, error)
	LinkByID(context.Context, string) (*model.Link, error)
	CountLinks(context.Context, dao.LinkFilter) (int, error)
	LinkStatusCounts(context.Context, dao.LinkFilter) (map[string]int, error)
	LinkHealthCounts(context.Context) (map[string]int, error)
	Tags(context.Context, string) ([]*model.Tag, error)
	GroupBelongsToCategory(context.Context, string, string) (bool, error)
	LinkExists(context.Context, string) (bool, error)
	RecordClick(context.Context, string) (bool, error)
	UpdateLinkHealth(context.Context, string, model.LinkHealth) (bool, error)
	UpdateLinkCheckExempt(context.Context, string, bool) (bool, error)
	InsertLinkWithHook(context.Context, *model.Link, dao.TransactionHook) error
	UpdateLink(context.Context, *model.Link) (bool, error)
	DeleteLink(context.Context, string) (bool, error)
	BulkUpdateLinks(context.Context, []string, string) (int, error)
	BulkDeleteLinks(context.Context, []string) (int, error)
	InsertCategory(context.Context, *model.Category) error
	UpdateCategory(context.Context, *model.Category) (bool, error)
	DeleteCategory(context.Context, string) (bool, error)
	InsertGroup(context.Context, *model.Group) error
	UpdateGroup(context.Context, *model.Group) (bool, error)
	DeleteGroup(context.Context, string) (bool, error)
	RenameTag(context.Context, string, string) (int, error)
	DeleteTag(context.Context, string) (int, error)
	SiteSettings(context.Context) (*model.SiteSettings, error)
	SaveSiteSettingsWithHook(context.Context, string, uint64, dao.TransactionHook) error
}

type faviconCacheStore interface {
	FaviconByLinkID(context.Context, string) (*model.FaviconCache, error)
	UpsertFavicon(context.Context, *model.FaviconCache) error
}

type Catalog struct {
	Site       Site
	Categories []*model.Category
	Groups     []*model.Group
	Links      []*model.Link
}

type GroupPage struct {
	Site     Site
	Category *model.Category
	Group    *model.Group
	Links    []*model.Link
	Total    int
	Page     int
	Size     int
}

type Service struct {
	store          Store
	checker        LinkChecker
	faviconClient  *http.Client
	faviconRunner  func(func())
	faviconNow     func() time.Time
	faviconSlots   chan struct{}
	faviconMu      sync.Mutex
	faviconJobs    map[string]struct{}
	checkJobs      *checkJobRegistry
	checkJobRunner func(func())
	profiles       *navprofile.Manager
	audit          *navaudit.Journal
}

func (s *Service) SetSiteProfile(profiles *navprofile.Manager) {
	s.profiles = profiles
}

func New(store Store) *Service {
	return &Service{
		store: store, checker: NewHTTPLinkChecker(),
		faviconClient:  newSafeHTTPClient(8*time.Second, true),
		faviconRunner:  func(task func()) { go task() },
		faviconNow:     time.Now,
		faviconSlots:   make(chan struct{}, 4),
		faviconJobs:    map[string]struct{}{},
		checkJobs:      newCheckJobRegistry(),
		checkJobRunner: func(task func()) { go task() },
	}
}
