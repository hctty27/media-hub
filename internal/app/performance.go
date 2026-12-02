package app

import (
	"container/list"
	"crypto/sha256"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"
)

const thumbnailBudget = 32 << 20
const thumbnailMaxSize = 1 << 20
const thumbnailTTL = 24 * time.Hour

var errThumbnailUnavailable = errors.New("Google Drive does not provide a thumbnail")

type performanceStats struct {
	upstreamMillis, upstreamRequests, mediaRequests, bytes, errors, rateLimits, tokenRefreshes, cacheHits, cacheMisses atomic.Uint64
	active atomic.Int64
}

type persistingTokenSource struct {
	app *App
	source oauth2.TokenSource
	last oauth2.Token
	generation uint64
	mu sync.Mutex
}

func (s *persistingTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.source.Token()
	if err != nil { return nil, err }
	if t.AccessToken != s.last.AccessToken || t.RefreshToken != s.last.RefreshToken || !t.Expiry.Equal(s.last.Expiry) {
		s.app.driveMu.Lock()
		if s.generation != s.app.driveGeneration { s.app.driveMu.Unlock(); return nil, fmt.Errorf("Drive connection changed") }
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = s.app.storeDriveToken(ctx, t)
		cancel()
		s.app.driveMu.Unlock()
		if err != nil { return nil, fmt.Errorf("persist refreshed token: %w", err) }
		s.last = *t
		s.app.perf.tokenRefreshes.Add(1)
	}
	return t, nil
}

type thumbEntry struct {
	key, contentType string
	data []byte
	expires time.Time
}
type thumbnailCache struct {
	mu sync.Mutex
	items map[string]*list.Element
	lru list.List
	bytes int
	group singleflight.Group
}
func (c *thumbnailCache) get(key string) (thumbEntry, bool) {
	c.mu.Lock(); defer c.mu.Unlock()
	el := c.items[key]
	if el == nil { return thumbEntry{}, false }
	e := el.Value.(thumbEntry)
	if time.Now().After(e.expires) { c.remove(el); return thumbEntry{},false }
	c.lru.MoveToFront(el)
	return e,true
}
func (c *thumbnailCache) remove(el *list.Element) {
	e := el.Value.(thumbEntry)
	delete(c.items,e.key); c.bytes-=len(e.data);c.lru.Remove(el)
}
func (c *thumbnailCache) put(e thumbEntry) {
	if len(e.data)>thumbnailMaxSize || len(e.data)==0 {return}
	c.mu.Lock(); defer c.mu.Unlock()
	if c.items==nil {c.items=make(map[string]*list.Element)}
	if el:=c.items[e.key];el!=nil {c.remove(el)}
	for c.bytes+len(e.data)>thumbnailBudget || len(c.items)>=4096 {c.remove(c.lru.Back())}
	c.items[e.key]=c.lru.PushFront(e);c.bytes+=len(e.data)
}
func (c *thumbnailCache) clear() {
	c.mu.Lock();defer c.mu.Unlock()
	c.items=nil;c.lru.Init();c.bytes=0
}
func (c *thumbnailCache) size() int {
	c.mu.Lock();defer c.mu.Unlock();return c.bytes
}

func (a *App) measuredDo(client *http.Client, req *http.Request) (*http.Response,error) {
	start:=time.Now()
	resp,err:=client.Do(req)
	a.perf.upstreamMillis.Add(uint64(time.Since(start).Milliseconds()))
	a.perf.upstreamRequests.Add(1)
	if err!=nil {a.perf.errors.Add(1)} else if resp.StatusCode>=400 {a.perf.errors.Add(1);if resp.StatusCode==429 {a.perf.rateLimits.Add(1)}}
	return resp,err
}

func (a *App) fetchThumbnail(ctx context.Context, client *http.Client, id, hint string) (thumbEntry,error) {
	// A stored thumbnailLink is only a hint. Resolve a new short-lived link if it fails.
	for attempt:=0;attempt<2;attempt++ {
		if hint=="" || attempt==1 {
			req,err:=http.NewRequestWithContext(ctx,http.MethodGet,driveAPIBase+"/files/"+url.PathEscape(id)+"?fields=thumbnailLink&supportsAllDrives=true",nil)
			if err!=nil{return thumbEntry{},err}
			resp,err:=a.measuredDo(client,req)
			if err!=nil{return thumbEntry{},err}
			var f struct {ThumbnailLink string `json:"thumbnailLink"`}
			if resp.StatusCode==http.StatusOK {err=json.NewDecoder(io.LimitReader(resp.Body,65536)).Decode(&f)} else {err=fmt.Errorf("thumbnail metadata: %s",resp.Status)}
			resp.Body.Close()
			if err!=nil{return thumbEntry{},err}
			hint=safeThumbnailURL(f.ThumbnailLink)
		}
		hint=safeThumbnailURL(hint)
		if hint=="" {return thumbEntry{},errThumbnailUnavailable}
		req,err:=http.NewRequestWithContext(ctx,http.MethodGet,hint,nil)
		if err!=nil{return thumbEntry{},err}
		resp,err:=a.measuredDo(client,req)
		if err!=nil{return thumbEntry{},err}
		if resp.StatusCode!=200 {resp.Body.Close();if resp.StatusCode==403||resp.StatusCode==404 {continue};return thumbEntry{},fmt.Errorf("thumbnail: %s",resp.Status)}
		data,err:=io.ReadAll(io.LimitReader(resp.Body,thumbnailMaxSize+1))
		resp.Body.Close()
		if err!=nil{return thumbEntry{},err}
		if len(data)>thumbnailMaxSize{return thumbEntry{},fmt.Errorf("thumbnail too large")}
		ct:=http.DetectContentType(data)
		if !strings.HasPrefix(ct,"image/") || ct=="image/svg+xml" {return thumbEntry{},fmt.Errorf("invalid thumbnail content")}
		return thumbEntry{data:data,contentType:ct,expires:time.Now().Add(thumbnailTTL)},nil
	}
	return thumbEntry{},fmt.Errorf("thumbnail unavailable")
}

func (a *App) serveThumbnail(w http.ResponseWriter,r *http.Request,client *http.Client,id,version,hint string,admin,edge bool) bool {
	key:=fmt.Sprintf("%p:%s:%s",client,id,version)
	e,ok:=a.thumbs.get(key)
	if ok {a.perf.cacheHits.Add(1)} else {
		a.perf.cacheMisses.Add(1)
		ch:=a.thumbs.group.DoChan(key,func()(any,error){
			if e,ok:=a.thumbs.get(key);ok{return e,nil}
			ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
			select {
			case a.thumbnailSlots <- struct{}{}:
				defer func(){<-a.thumbnailSlots}()
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			e,err:=a.fetchThumbnail(ctx,client,id,hint)
			if err!=nil{return nil,err}
			e.key=key
			a.driveMu.Lock()
			if client==a.driveHTTP {a.thumbs.put(e)}
			a.driveMu.Unlock()
			return e,nil
		})
		select {
		case <-r.Context().Done():return true
		case result:=<-ch:
			if result.Err!=nil {if errors.Is(result.Err,errThumbnailUnavailable) {return false};http.NotFound(w,r);return true}
			e=result.Val.(thumbEntry)
		}
	}
	// Recheck immediately before making a response eligible for shared caching.
	if edge {
		var published bool
		err := a.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM assets a JOIN resources res ON res.id=a.resource_id
			WHERE a.id=$1::uuid AND res.id=$2::uuid AND res.published AND a.drive_file_id=$3 AND COALESCE(a.modified_time::text,'')=$4)`,
			r.PathValue("id"), r.PathValue("resource"), id, version).Scan(&published)
		if err != nil || !published { http.NotFound(w,r); return true }
	}
	if !admin {
		e = a.publicWatermarkedThumbnail(e, r.PathValue("id"))
	}
	w.Header().Set("Content-Type",e.contentType)
	w.Header().Set("Cache-Control",thumbnailCacheControl(admin, edge))
	etag:=fmt.Sprintf("\"%x\"",sha256.Sum256(e.data))
	w.Header().Set("ETag",etag)
	if !admin && r.Header.Get("If-None-Match")==etag {w.WriteHeader(http.StatusNotModified);return true}
	w.Header().Set("Content-Length",fmt.Sprint(len(e.data)))
	if r.Method!=http.MethodHead {n,_:=w.Write(e.data);a.perf.bytes.Add(uint64(n))}
	return true
}

func pageParams(r *http.Request, fallback int)(int,int){
	limit,offset:=fallback,0
	if n,err:=fmt.Sscanf(r.URL.Query().Get("limit"),"%d",&limit);err!=nil||n!=1||limit<1||limit>100 {limit=fallback}
	if n,err:=fmt.Sscanf(r.URL.Query().Get("offset"),"%d",&offset);err!=nil||n!=1||offset<0||offset>100000 {offset=0}
	return limit,offset
}

func (a *App) adminPerformance(w http.ResponseWriter,r *http.Request) {
	p:=&a.perf
	n:=p.upstreamRequests.Load(); avg:=uint64(0);if n>0 {avg=p.upstreamMillis.Load()/n}
	writeJSON(w,200,map[string]any{"average_upstream_ms":avg,"upstream_requests":n,"media_requests":p.mediaRequests.Load(),"active":p.active.Load(),"bytes":p.bytes.Load(),"errors":p.errors.Load(),"rate_limits":p.rateLimits.Load(),"token_refreshes":p.tokenRefreshes.Load(),"cache_hits":p.cacheHits.Load(),"cache_misses":p.cacheMisses.Load(),"cache_bytes":a.thumbs.size()})
}
