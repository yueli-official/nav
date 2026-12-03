package catalog

import (
	"context"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/model"
	"github.com/yueli-official/nav/api/internal/navcause"
)

type AdminCheckPage struct {
	Links          []*model.Link
	Total          int
	CheckableTotal int
	Counts         map[string]int
}

func (s *Service) AdminChecks(ctx context.Context, filter dao.LinkFilter) (*AdminCheckPage, error) {
	filter.Sort = "health"
	links, err := s.store.Links(ctx, filter)
	if err != nil {
		return nil, err
	}
	total, err := s.store.CountLinks(ctx, filter)
	if err != nil {
		return nil, err
	}
	checkableFilter := filter
	checkableFilter.ExcludeHealthCheckExempt = true
	checkableTotal, err := s.store.CountLinks(ctx, checkableFilter)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.LinkHealthCounts(ctx)
	if err != nil {
		return nil, err
	}
	return &AdminCheckPage{Links: links, Total: total, CheckableTotal: checkableTotal, Counts: counts}, nil
}

func (s *Service) SetHealthCheckExemption(ctx context.Context, id string, exempt bool) (*model.Link, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, navcause.Validation("id", "required", nil)
	}
	updated, err := s.store.UpdateLinkCheckExempt(ctx, id, exempt)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, navcause.NotFound(id)
	}
	link, err := s.store.LinkByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if link == nil {
		return nil, navcause.NotFound(id)
	}
	return link, nil
}

func (s *Service) RunChecks(ctx context.Context, ids []string) ([]*model.Link, error) {
	if len(ids) > 50 {
		return nil, navcause.Validation("ids", "maximum", map[string]any{"max": 50})
	}
	ids = normalize(ids, max(len(ids), 1))
	if len(ids) == 0 {
		return nil, navcause.Validation("ids", "required", nil)
	}
	links, err := s.store.LinksByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(links) != len(ids) {
		return nil, navcause.NotFound("one_or_more_links")
	}
	return s.runLinkChecks(ctx, checkableLinks(links))
}

func (s *Service) RunFilteredChecks(ctx context.Context, filter dao.LinkFilter) ([]*model.Link, error) {
	filter.Page = 0
	filter.Size = 0
	filter.Sort = "health"
	filter.ExcludeHealthCheckExempt = true
	links, err := s.store.Links(ctx, filter)
	if err != nil {
		return nil, err
	}
	return s.runLinkChecks(ctx, links)
}

func (s *Service) runLinkChecks(ctx context.Context, links []*model.Link) ([]*model.Link, error) {
	return s.runLinkChecksWithProgress(ctx, links, nil)
}

func (s *Service) runLinkChecksWithProgress(ctx context.Context, links []*model.Link, onCompleted func()) ([]*model.Link, error) {
	links = checkableLinks(links)
	if len(links) == 0 {
		return []*model.Link{}, nil
	}
	results := make([]*model.Link, len(links))
	jobs := make(chan int)
	var (
		workers  sync.WaitGroup
		firstErr error
		errOnce  sync.Once
	)
	workerCount := min(12, len(links))
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for index := range jobs {
				link := links[index]
				health := s.checker.Check(ctx, link.URL)
				health.CheckedAt = gtime.Now()
				updated, updateErr := s.store.UpdateLinkHealth(ctx, link.ID, health)
				if updateErr != nil || !updated {
					if updateErr == nil {
						updateErr = navcause.NotFound(link.ID)
					}
					errOnce.Do(func() { firstErr = updateErr })
					continue
				}
				link.HealthStatus = health.Status
				link.HealthHTTPStatus = health.HTTPStatus
				link.HealthLatencyMS = health.LatencyMS
				link.HealthError = health.Error
				link.LastCheckedAt = health.CheckedAt
				results[index] = link
				if onCompleted != nil {
					onCompleted()
				}
			}
		}()
	}
	for index := range links {
		jobs <- index
	}
	close(jobs)
	workers.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return results, nil
}

func checkableLinks(links []*model.Link) []*model.Link {
	result := make([]*model.Link, 0, len(links))
	for _, link := range links {
		if link != nil && !link.HealthCheckExempt {
			result = append(result, link)
		}
	}
	return result
}
