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
	rows, err := a.db.Query(r.Context(), `SELECT category, COUNT(*) FROM resources GROUP BY category ORDER BY category`)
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
	if in.Category != nil {
		c := strings.TrimSpace(*in.Category)
		if c=="" || len(c)>48 { return false }
		in.Category = &c
	}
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
		category=COALESCE($4::text,category), metadata_locked=true, updated_at=NOW()
		WHERE id=ANY($1::text[]::uuid[])`, in.IDs,in.Published,in.Featured,in.Category)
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

func (a *App) adminRenameCategory(w http.ResponseWriter, r *http.Request) {
	oldName := strings.TrimSpace(r.PathValue("name"))
	if oldName == "" || len(oldName) > 48 {
		writeError(w, http.StatusBadRequest, "invalid category name")
		return
	}
	var input struct { Name string `json:"name"` }
	if decodeJSON(r, &input) != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len(input.Name) > 48 {
		writeError(w, http.StatusBadRequest, "new category name is invalid")
		return
	}
	if input.Name == oldName {
		writeJSON(w, http.StatusOK, map[string]any{"updated": 0, "category": oldName})
		return
	}
	ctx := r.Context()
	tx, err := a.db.Begin(ctx)
	if err != nil { writeError(w, http.StatusInternalServerError, "could not begin category rename"); return }
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `UPDATE resources SET category=$2, metadata_locked=true, updated_at=NOW() WHERE category=$1`, oldName, input.Name)
	if err != nil { writeError(w, http.StatusInternalServerError, "could not rename category"); return }
	if err := tx.Commit(ctx); err != nil { writeError(w, http.StatusInternalServerError, "could not commit category rename"); return }
	writeJSON(w, http.StatusOK, map[string]any{"updated": tag.RowsAffected(), "category": input.Name})
}
