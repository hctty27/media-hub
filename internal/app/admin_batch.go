package app

import (
	"net/http"
	"errors"
	"sort"
	"regexp"
	"strings"
)

var adminResourceID = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (a *App) adminCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT name, COUNT(DISTINCT resource_id) FROM (
		SELECT c.name, rc.resource_id FROM resource_categories rc JOIN categories c ON c.id=rc.category_id
		UNION ALL SELECT '未分类', r.id FROM resources r WHERE NOT EXISTS (
			SELECT 1 FROM resource_categories rc WHERE rc.resource_id=r.id)
	) names GROUP BY name ORDER BY name`)
	if err != nil { writeError(w, 500, "could not load categories"); return }
	defer rows.Close()
	type categoryCount struct { Name string `json:"name"`; Count int64 `json:"count"` }
	items := make([]categoryCount, 0)
	for rows.Next() {
		var item categoryCount
		if err := rows.Scan(&item.Name, &item.Count); err != nil { writeError(w, 500, "could not read categories"); return }
		items = append(items, item)
	}
	if rows.Err() != nil { writeError(w, 500, "could not read categories"); return }
	writeJSON(w, 200, map[string]any{"items": items})
}

type adminBatchInput struct {
	IDs []string `json:"ids"`
	Published *bool `json:"published"`
	Featured *bool `json:"featured"`
	Category *string `json:"category"`
	CategoryIDs []int64 `json:"category_ids"`
	CategoryMode string `json:"category_mode"`
}

func (in *adminBatchInput) valid() bool {
	if len(in.IDs)==0 || len(in.IDs)>100 || (in.Published==nil && in.Featured==nil && in.Category==nil && in.CategoryIDs==nil) { return false }
	seen := make(map[string]bool, len(in.IDs))
	for i, id := range in.IDs {
		id = strings.ToLower(id)
		if !adminResourceID.MatchString(id) || seen[id] { return false }
		seen[id] = true
		in.IDs[i] = id
	}
	if in.Category != nil { return false }
	if in.CategoryIDs!=nil {
		if !validTaxonomyIDs(in.CategoryIDs) || in.Category!=nil { return false }
		if in.CategoryMode!="add" && in.CategoryMode!="remove" && in.CategoryMode!="replace" { return false }
		if in.CategoryMode!="replace" && len(in.CategoryIDs)==0 { return false }
	} else if in.CategoryMode!="" { return false }
	return true
}

func (a *App) adminBatchResources(w http.ResponseWriter, r *http.Request) {
	var in adminBatchInput
	if decodeJSON(r,&in)!=nil || !in.valid() { writeError(w,400,"invalid batch request"); return }
	ctx := r.Context()
	tx, err := a.db.Begin(ctx)
	if err != nil { writeError(w,500,"could not begin update"); return }
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id::text FROM resources WHERE id=ANY($1::text[]::uuid[]) ORDER BY id FOR UPDATE`, in.IDs)
	if err != nil { writeError(w,500,"could not load resources for update"); return }
	ids := make([]string,0,len(in.IDs))
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil { rows.Close(); writeError(w,500,"could not read resources for update"); return }
		ids = append(ids,id)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil { writeError(w,500,"could not read resources for update"); return }
	if len(ids)!=len(in.IDs) { writeError(w,404,"one or more resources not found"); return }
	tag, err := tx.Exec(ctx, `UPDATE resources SET
		published=COALESCE($2::boolean,published), featured=COALESCE($3::boolean,featured),
		metadata_locked=true, updated_at=NOW()
		WHERE id=ANY($1::text[]::uuid[])`, in.IDs,in.Published,in.Featured)
	if err != nil { writeError(w,500,"could not update resources"); return }
	if tag.RowsAffected()!=int64(len(in.IDs)) { writeError(w,404,"one or more resources not found"); return }
	if in.CategoryIDs!=nil {
		for _,id:=range ids {
			next:=in.CategoryIDs
			if in.CategoryMode!="replace" {
				var current []int64
				if err:=tx.QueryRow(ctx,`SELECT ARRAY(SELECT category_id FROM resource_categories WHERE resource_id=$1::uuid ORDER BY category_id)`,id).Scan(&current);err!=nil {
					writeError(w,500,"could not read categories");return
				}
				set:=make(map[int64]bool)
				for _,cid:=range current { set[cid]=true }
				for _,cid:=range in.CategoryIDs {
					if in.CategoryMode=="add" { set[cid]=true } else { delete(set,cid) }
				}
				next=make([]int64,0,len(set))
				for cid:=range set { next=append(next,cid) }
				sort.Slice(next,func(i,j int)bool{return next[i]<next[j]})
			}
			if err:=replaceResourceTaxonomy(ctx,tx,id,next);err!=nil {
				if errors.Is(err,errInvalidTaxonomy) { writeError(w,400,err.Error());return }
				writeError(w,500,"could not update categories");return
			}
		}
	}
	if tx.Commit(ctx)!=nil { writeError(w,500,"could not commit update"); return }
	result := map[string]any{"updated":tag.RowsAffected()}
	// Unpublishing must invalidate shared edge thumbnails. Purge only this
	// MediaHub thumbnail URL prefix, never the entire Cloudflare zone.
	if in.Published!=nil && !*in.Published {
		if err := a.purgeThumbnailPrefix(r, ""); err != nil {
			result["warning"] = "资源已下架，但 CDN 缩略图缓存清理失败，请手动清理 MediaHub 缩略图缓存。"
		}
	}
	writeJSON(w,200,result)
}

// Retire name-based mutations: names may be duplicated across groups.
func (a *App) adminRenameCategory(w http.ResponseWriter, r *http.Request) {
	writeError(w,http.StatusGone,"use /api/admin/category-tree/{id} to edit categories")
}
