package dao

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/yueli-official/nav/api/internal/model"
)

type linkHealthMutation struct {
	HealthStatus     string      `orm:"health_status"`
	HealthHTTPStatus any         `orm:"health_http_status"`
	HealthLatencyMS  any         `orm:"health_latency_ms"`
	HealthError      string      `orm:"health_error"`
	LastCheckedAt    *gtime.Time `orm:"last_checked_at"`
}

type linkHealthCheckExemptionMutation struct {
	HealthCheckExempt bool        `orm:"health_check_exempt"`
	UpdatedAt         *gtime.Time `orm:"updated_at"`
}

func (p *PG) LinkHealthCounts(ctx context.Context) (map[string]int, error) {
	counts := map[string]int{"all": 0, "unchecked": 0, "healthy": 0, "redirected": 0, "broken": 0, "timeout": 0, "error": 0, "exempt": 0}
	effectiveHealth := "CASE WHEN health_check_exempt THEN 'exempt' ELSE health_status END"
	rows, err := p.db.Model(tLinks).Ctx(ctx).
		Fields(effectiveHealth + " AS effective_health, COUNT(*) AS total").
		Group(effectiveHealth).All()
	if err != nil {
		return nil, gerror.Wrap(err, "count navigation link health")
	}
	for _, row := range rows {
		status, count := row["effective_health"].String(), row["total"].Int()
		counts[status] = count
		counts["all"] += count
	}
	return counts, nil
}

func (p *PG) UpdateLinkHealth(ctx context.Context, id string, health model.LinkHealth) (bool, error) {
	var httpStatus any
	if health.HTTPStatus > 0 {
		httpStatus = health.HTTPStatus
	} else {
		httpStatus = gdb.Raw("NULL")
	}
	var latency any
	if health.LatencyMS > 0 {
		latency = health.LatencyMS
	} else {
		latency = gdb.Raw("NULL")
	}
	result, err := p.db.Model(tLinks).Ctx(ctx).Where("id", id).Data(linkHealthMutation{
		HealthStatus: health.Status, HealthHTTPStatus: httpStatus, HealthLatencyMS: latency,
		HealthError: health.Error, LastCheckedAt: health.CheckedAt,
	}).Update()
	if err != nil {
		return false, gerror.Wrap(err, "update navigation link health")
	}
	changed, err := result.RowsAffected()
	return changed > 0, gerror.Wrap(err, "read navigation health update result")
}

func (p *PG) UpdateLinkCheckExempt(ctx context.Context, id string, exempt bool) (bool, error) {
	result, err := p.db.Model(tLinks).Ctx(ctx).Where("id", id).Data(linkHealthCheckExemptionMutation{
		HealthCheckExempt: exempt,
		UpdatedAt:         gtime.Now(),
	}).Update()
	if err != nil {
		return false, gerror.Wrap(err, "update navigation link health check exemption")
	}
	changed, err := result.RowsAffected()
	return changed > 0, gerror.Wrap(err, "read navigation health check exemption result")
}
