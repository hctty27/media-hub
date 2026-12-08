package app

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type taxonomyCategory struct {
	ID int64 `json:"id"`
	ParentID *int64 `json:"parent_id"`
	Level int16 `json:"level"`
	Name string `json:"name"`
	SortOrder int `json:"sort_order"`
	Enabled bool `json:"enabled"`
	Count int64 `json:"count"`
}

func (a *App) taxonomyList(w http.ResponseWriter, r *http.Request, public bool) {
	rows, err := a.db.Query(r.Context(), `
		SELECT c.id,c.parent_id,c.level,c.name,c.sort_order,c.enabled,
			COUNT(DISTINCT res.id)
		FROM categories c
		LEFT JOIN categories parent ON parent.id=c.parent_id
		LEFT JOIN categories leaf ON leaf.level=2 AND (leaf.id=c.id OR leaf.parent_id=c.id)
			AND (NOT $1 OR leaf.enabled)
		LEFT JOIN resource_categories rc ON rc.category_id=leaf.id
		LEFT JOIN resources res ON res.id=rc.resource_id AND (NOT $1 OR res.published)
		WHERE NOT $1 OR (c.enabled AND (parent.id IS NULL OR parent.enabled))
		GROUP BY c.id
		ORDER BY c.level,c.parent_id NULLS FIRST,c.sort_order,c.id
	`, public)
	if err != nil { writeError(w,500,"could not load category tree"); return }
	defer rows.Close()
	items := make([]taxonomyCategory,0)
	for rows.Next() {
		var c taxonomyCategory
		if err:=rows.Scan(&c.ID,&c.ParentID,&c.Level,&c.Name,&c.SortOrder,&c.Enabled,&c.Count); err!=nil {
			writeError(w,500,"could not read category tree"); return
		}
		items=append(items,c)
	}
	if rows.Err()!=nil { writeError(w,500,"could not read category tree"); return }
	writeJSON(w,200,map[string]any{"items":items})
}

func (a *App) adminTaxonomyList(w http.ResponseWriter,r *http.Request) { a.taxonomyList(w,r,false) }
func (a *App) publicTaxonomyList(w http.ResponseWriter,r *http.Request) { a.taxonomyList(w,r,true) }

type taxonomyInput struct {
	Name string `json:"name"`
	ParentID *int64 `json:"parent_id"`
	SortOrder int `json:"sort_order"`
	Enabled *bool `json:"enabled"`
}

func (in *taxonomyInput) valid() bool {
	in.Name=strings.TrimSpace(in.Name)
	return in.Name!="" && utf8.RuneCountInString(in.Name)<=80 &&
		(in.ParentID==nil || *in.ParentID>0)
}

func taxonomyWriteError(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err,&pgErr) {
		switch pgErr.Code {
		case "23505": writeError(w,409,"category name already exists in this group"); return
		case "23001","23503","23514": writeError(w,409,"category hierarchy or existing associations prevent this change"); return
		}
	}
	writeError(w,500,"could not save category")
}

func (a *App) adminTaxonomyCreate(w http.ResponseWriter,r *http.Request) {
	var in taxonomyInput
	if decodeJSON(r,&in)!=nil || !in.valid() { writeError(w,400,"invalid category"); return }
	level:=1
	if in.ParentID!=nil { level=2 }
	var id int64
	err:=a.db.QueryRow(r.Context(),`
		INSERT INTO categories(parent_id,level,name,sort_order,enabled)
		VALUES($1,$2,$3,$4,COALESCE($5::boolean,true)) RETURNING id
	`,in.ParentID,level,in.Name,in.SortOrder,in.Enabled).Scan(&id)
	if err!=nil { taxonomyWriteError(w,err); return }
	writeJSON(w,201,map[string]any{"id":id})
}

func (a *App) adminTaxonomyUpdate(w http.ResponseWriter,r *http.Request) {
	id,err:=strconv.ParseInt(r.PathValue("id"),10,64)
	var in taxonomyInput
	if err!=nil || id<=0 || decodeJSON(r,&in)!=nil || !in.valid() {
		writeError(w,400,"invalid category"); return
	}
	// The level is immutable; moving a child is allowed only to a root.
	tag,err:=a.db.Exec(r.Context(),`
		UPDATE categories SET name=$2,parent_id=$3,sort_order=$4,
			enabled=COALESCE($5::boolean,enabled),updated_at=NOW()
		WHERE id=$1
	`,id,in.Name,in.ParentID,in.SortOrder,in.Enabled)
	if err!=nil { taxonomyWriteError(w,err); return }
	if tag.RowsAffected()==0 { writeError(w,404,"category not found"); return }
	writeJSON(w,200,map[string]any{"updated":true})
}

func (a *App) adminTaxonomyDelete(w http.ResponseWriter,r *http.Request) {
	id,err:=strconv.ParseInt(r.PathValue("id"),10,64)
	if err!=nil || id<=0 { writeError(w,400,"invalid category"); return }
	tag,err:=a.db.Exec(r.Context(),`DELETE FROM categories WHERE id=$1`,id)
	if err!=nil { taxonomyWriteError(w,err); return }
	if tag.RowsAffected()==0 { writeError(w,404,"category not found"); return }
	writeJSON(w,200,map[string]any{"deleted":true})
}

func (a *App) adminResourceTaxonomy(w http.ResponseWriter,r *http.Request) {
	id:=r.PathValue("id")
	if !adminResourceID.MatchString(id) { writeError(w,400,"invalid resource"); return }
	var ids []int64
	err:=a.db.QueryRow(r.Context(),`
		SELECT ARRAY(SELECT category_id FROM resource_categories
			WHERE resource_id=res.id ORDER BY category_id)
		FROM resources res WHERE res.id=$1::uuid
	`,id).Scan(&ids)
	if errors.Is(err,pgx.ErrNoRows) { writeError(w,404,"resource not found"); return }
	if err!=nil { writeError(w,500,"could not load resource categories"); return }
	if ids==nil { ids=make([]int64,0) }
	writeJSON(w,200,map[string]any{"category_ids":ids})
}

func validTaxonomyIDs(ids []int64) bool {
	if ids==nil || len(ids)>100 { return false }
	seen:=make(map[int64]bool,len(ids))
	for _,id:=range ids {
		if id<=0 || seen[id] { return false }
		seen[id]=true
	}
	return true
}

var errInvalidTaxonomy = errors.New("select existing enabled second-level categories")

// The caller must hold a row lock on each affected resource. Existing disabled
// links may be retained, but a disabled category cannot be newly assigned.
func replaceResourceTaxonomy(ctx context.Context,tx pgx.Tx,id string,ids []int64) error {
	if !validTaxonomyIDs(ids) { return errInvalidTaxonomy }
	rows,err:=tx.Query(ctx,`
		SELECT c.id FROM categories c JOIN categories p ON p.id=c.parent_id
		WHERE c.id=ANY($1::bigint[]) AND c.level=2
		AND ((c.enabled AND p.enabled) OR EXISTS (
			SELECT 1 FROM resource_categories rc WHERE rc.resource_id=$2::uuid AND rc.category_id=c.id
		))
		ORDER BY c.id FOR SHARE OF c,p
	`,ids,id)
	if err!=nil { return err }
	count:=0
	for rows.Next() {
		var cid int64
		if err:=rows.Scan(&cid);err!=nil { rows.Close();return err }
		count++
	}
	rowsErr:=rows.Err()
	rows.Close()
	if rowsErr!=nil { return rowsErr }
	if count!=len(ids) { return errInvalidTaxonomy }
	if _,err=tx.Exec(ctx,`DELETE FROM resource_categories WHERE resource_id=$1::uuid`,id);err!=nil { return err }
	_,err=tx.Exec(ctx,`
		INSERT INTO resource_categories(resource_id,category_id)
		SELECT $1::uuid,unnest($2::bigint[])
	`,id,ids)
	return err
}

func (a *App) adminSetResourceTaxonomy(w http.ResponseWriter,r *http.Request) {
	id:=r.PathValue("id")
	var in struct { CategoryIDs []int64 `json:"category_ids"` }
	if !adminResourceID.MatchString(id) || decodeJSON(r,&in)!=nil || !validTaxonomyIDs(in.CategoryIDs) {
		writeError(w,400,"invalid category selection"); return
	}
	ctx:=r.Context()
	tx,err:=a.db.Begin(ctx)
	if err!=nil { writeError(w,500,"could not begin category update"); return }
	defer tx.Rollback(ctx)
	var exists string
	err=tx.QueryRow(ctx,`SELECT id::text FROM resources WHERE id=$1::uuid FOR UPDATE`,id).Scan(&exists)
	if errors.Is(err,pgx.ErrNoRows) { writeError(w,404,"resource not found"); return }
	if err!=nil { writeError(w,500,"could not lock resource"); return }
	if err=replaceResourceTaxonomy(ctx,tx,id,in.CategoryIDs);err!=nil {
		if errors.Is(err,errInvalidTaxonomy) { writeError(w,400,err.Error()); return }
		writeError(w,500,"could not save categories"); return
	}
	if _,err=tx.Exec(ctx,`UPDATE resources SET metadata_locked=true,updated_at=NOW() WHERE id=$1::uuid`,id);err!=nil {
		writeError(w,500,"could not save categories"); return
	}
	if tx.Commit(ctx)!=nil { writeError(w,500,"could not commit categories"); return }
	writeJSON(w,200,map[string]any{"updated":true,"category_ids":in.CategoryIDs})
}
