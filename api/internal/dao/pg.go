package dao

import (
	"encoding/json"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/yueli-official/nav/api/internal/model"
)

const (
	tCategories = "nav_categories"
	tGroups     = "nav_groups"
	tLinks      = "nav_links"
	tFavicons   = "nav_link_favicons"
	tSettings   = "nav_site_settings"
)

type PG struct {
	db gdb.DB
}

func NewPG(db gdb.DB) *PG {
	return &PG{db: db}
}

func mutation(link *model.Link) linkMutation {
	tags, _ := json.Marshal(link.Tags)
	keywords, _ := json.Marshal(link.Keywords)
	return linkMutation{
		CategoryID:   link.CategoryID,
		GroupID:      link.GroupID,
		Title:        link.Title,
		URL:          link.URL,
		Description:  link.Description,
		Tags:         string(tags),
		Keywords:     string(keywords),
		Kind:         link.Kind,
		Featured:     link.Featured,
		Status:       link.Status,
		SortOrder:    link.SortOrder,
		SubmitterSub: link.SubmitterSub,
		UpdatedAt:    gtime.Now(),
	}
}

func insertMutation(link *model.Link) linkInsertMutation {
	data := mutation(link)
	return linkInsertMutation{
		SubmittedForReview: link.SubmittedForReview,
		ID:                 link.ID, CategoryID: data.CategoryID, GroupID: data.GroupID,
		Title: data.Title, URL: data.URL, Description: data.Description,
		Tags: data.Tags, Keywords: data.Keywords, Kind: data.Kind,
		Featured: data.Featured, Status: data.Status, SortOrder: data.SortOrder,
		SubmitterSub: data.SubmitterSub,
		UpdatedAt:    data.UpdatedAt,
	}
}
