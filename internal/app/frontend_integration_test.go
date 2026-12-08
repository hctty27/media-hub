package app

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFrontendPostgreSQLIntegration(t *testing.T) {
	dsn := os.Getenv("MEDIA_HUB_TEST_DATABASE_URL")
	if dsn == "" { t.Skip("dedicated test database not configured") }
	ctx,cancel := context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	a,err := New(ctx,Config{DatabaseURL:dsn,AdminPassword:"mediahub-integration-password",SessionDays:1,EncryptionKey:make([]byte,32)})
	if err != nil { t.Fatal(err) }
	defer a.Close()
	id := randomUUID()
	slug := "vue-test-"+id
	source := "integration:"+id
	_,err=a.db.Exec(ctx,`INSERT INTO resources(id,source_id,slug,title,description,category,published) VALUES($1,$2,$3,$4,$5,$6,true)`,id,source,slug,"测试 <资源>","描述 \"内容\"","测试分类")
	if err != nil { t.Fatal(err) }
	var root,first,second int64
	defer func(){
		_,_=a.db.Exec(context.Background(),`DELETE FROM resources WHERE id=$1`,id)
		_,_=a.db.Exec(context.Background(),`DELETE FROM categories WHERE id=ANY($1::bigint[])`,[]int64{first,second})
		_,_=a.db.Exec(context.Background(),`DELETE FROM categories WHERE id=$1`,root)
	}()
	if err:=a.db.QueryRow(ctx,`INSERT INTO categories(level,name) VALUES(1,$1) RETURNING id`, "integration-"+id).Scan(&root);err!=nil{t.Fatal(err)}
	if err:=a.db.QueryRow(ctx,`INSERT INTO categories(level,parent_id,name) VALUES(2,$1,'测试分类') RETURNING id`,root).Scan(&first);err!=nil{t.Fatal(err)}
	if err:=a.db.QueryRow(ctx,`INSERT INTO categories(level,parent_id,name) VALUES(2,$1,'Batch category') RETURNING id`,root).Scan(&second);err!=nil{t.Fatal(err)}
	if _,err:=a.db.Exec(ctx,`INSERT INTO resource_categories(resource_id,category_id) VALUES($1,$2)`,id,first);err!=nil{t.Fatal(err)}
	_,err=a.db.Exec(ctx,`INSERT INTO assets(id,resource_id,drive_file_id,name,mime_type) VALUES($1,$2,$3,'test.jpg','image/jpeg')`,randomUUID(),id,source+":image")
	if err != nil { t.Fatal(err) }
	h:=a.Handler()
	w:=frontendRequest(h,"GET","/api/health","",nil)
	if w.Code!=200 { t.Fatalf("health: %d",w.Code) }
	w=frontendRequest(h,"GET","/resources/"+slug,"",nil)
	if w.Code!=200 || !strings.Contains(w.Body.String(),"测试 &lt;资源&gt; — MP 18+") || !strings.Contains(w.Body.String(),"描述 &#34;内容&#34;") {t.Fatalf("SEO: %d %s",w.Code,w.Body.String())}
	var detail ResourceDetail
	responseJSON(t,frontendRequest(h,"GET","/api/public/resources/"+slug,"",nil),&detail)
	if detail.ID!=id || len(detail.Assets)!=1 || detail.ImageCount!=1 {t.Fatalf("detail mismatch: %+v",detail)}
	thumbURL := publicThumbnailURL(id,detail.Assets[0].ID)
	if detail.CoverURL!=thumbURL || detail.Assets[0].ThumbnailURL!=thumbURL {t.Fatal("public list and gallery previews must use the thumbnail route")}
	contentURL, err := url.Parse(detail.Assets[0].ContentURL)
	if err != nil || contentURL.Path != "/api/public/assets/"+detail.Assets[0].ID+"/content" ||
		contentURL.Query().Get("expires") == "" || contentURL.Query().Get("sig") == "" {
		t.Fatal("public image detail must provide a signed high-resolution proxy URL")
	}
	w=frontendRequest(h,"GET",contentURL.Path,"",nil)
	if w.Code!=http.StatusForbidden {t.Fatal("public original image endpoint must reject unsigned access")}
	w=frontendRequest(h,"GET",detail.Assets[0].ContentURL,"",nil)
	if w.Code!=http.StatusServiceUnavailable {t.Fatalf("signed image proxy should pass authorization before storage lookup, got %d",w.Code)}
	w=frontendRequest(h,"GET",thumbURL+"?unexpected=1","",nil)
	if w.Code!=404 || w.Header().Get("Cache-Control")!="private, no-store" {t.Fatal("noncanonical thumbnail request must not be cached")}
	var list struct{Items []ResourceCard;Total int}
	responseJSON(t,frontendRequest(h,"GET","/api/public/resources?kind=image&q="+url.QueryEscape("测试 <资源>"),"",nil),&list)
	if list.Total<1 {t.Fatal("resource search returned no results")}
	// The featured filter must exclude non-featured resources and include them once featured.
	var featuredList struct{Items []ResourceCard;Total int}
	responseJSON(t,frontendRequest(h,"GET","/api/public/resources?featured=true&q="+url.QueryEscape("测试 <资源>"),"",nil),&featuredList)
	if featuredList.Total!=0 || len(featuredList.Items)!=0 {t.Fatal("featured=true must not return non-featured resources")}
	if _,err:=a.db.Exec(ctx,`UPDATE resources SET featured=true WHERE id=$1`,id);err!=nil{t.Fatal(err)}
	responseJSON(t,frontendRequest(h,"GET","/api/public/resources?featured=true&q="+url.QueryEscape("测试 <资源>"),"",nil),&featuredList)
	if featuredList.Total!=1 || len(featuredList.Items)!=1 || featuredList.Items[0].ID!=id {t.Fatalf("featured=true must return the featured resource: %+v",featuredList)}
	if _,err:=a.db.Exec(ctx,`UPDATE resources SET featured=false WHERE id=$1`,id);err!=nil{t.Fatal(err)}
	w=frontendRequest(h,"GET","/sitemap.xml","",nil)
	if w.Code!=http.StatusGone || strings.Contains(w.Body.String(),slug) { t.Fatal("sitemap must be disabled for the non-indexed public site") }
	w=frontendRequest(h,"POST","/api/admin/login",`{"password":"mediahub-integration-password"}`,nil)
	if w.Code!=200 {t.Fatalf("login: %d %s",w.Code,w.Body.String())}
	var cookie *http.Cookie
	for _, c:=range w.Result().Cookies(){if c.Name==sessionCookieName{cookie=c}}
	if cookie==nil || !cookie.HttpOnly { t.Fatal("session cookie missing or insecure") }
	defer frontendRequest(h,"POST","/api/admin/logout","{}",cookie)
	// Filter and count must agree across the complete resource catalog.
	var filtered struct{Items []ResourceCard;Total int}
	responseJSON(t,frontendRequest(h,"GET","/api/admin/resources?status=published&kind=image&category="+url.QueryEscape("测试分类"),"",cookie),&filtered)
	found:=false
	for _,item:=range filtered.Items{if item.ID==id{found=true}}
	if !found||filtered.Total<1{t.Fatal("admin global filter omitted matching resource")}
	batchBody:=fmt.Sprintf(`{"ids":["%s"],"published":false,"category_ids":[%d],"category_mode":"replace"}`,id,second)
	w=frontendRequest(h,"PATCH","/api/admin/resources/batch",batchBody,nil)
	if w.Code!=401{t.Fatalf("unauthenticated batch: %d",w.Code)}
	w=frontendRequest(h,"PATCH","/api/admin/resources/batch",`{"ids":["`+id+`","`+randomUUID()+`"],"published":false}`,cookie)
	if w.Code!=404{t.Fatalf("missing batch resource: %d %s",w.Code,w.Body.String())}
	var published bool
	if err:=a.db.QueryRow(ctx,`SELECT published FROM resources WHERE id=$1`,id).Scan(&published);err!=nil||!published{t.Fatal("batch update did not roll back")}
	w=frontendRequest(h,"PATCH","/api/admin/resources/batch",batchBody,cookie)
	if w.Code!=200{t.Fatalf("batch update: %d %s",w.Code,w.Body.String())}
	var dbCategory int64
	var dbPublished bool
	if err:=a.db.QueryRow(ctx,`SELECT rc.category_id,r.published FROM resources r JOIN resource_categories rc ON rc.resource_id=r.id WHERE r.id=$1`,id).Scan(&dbCategory,&dbPublished);err!=nil{t.Fatal(err)}
	if dbCategory!=second||dbPublished{t.Fatalf("batch persisted unexpected values: category=%d published=%v",dbCategory,dbPublished)}
	// Stale legacy field must not affect either name filtering or text search.
	for _,filter:=range []string{"category="+url.QueryEscape("测试分类"),"q="+url.QueryEscape("测试分类")} {
		var stale struct{Items []ResourceCard;Total int}
		responseJSON(t,frontendRequest(h,"GET","/api/admin/resources?"+filter,"",cookie),&stale)
		for _,item:=range stale.Items{if item.ID==id{t.Fatalf("stale category matched %s",filter)}}
	}
	w=frontendRequest(h,"PATCH","/api/admin/resources/batch",`{"ids":["`+id+`"],"category":"free text"}`,cookie)
	if w.Code!=400{t.Fatalf("legacy category batch must be rejected: %d",w.Code)}
	filtered=struct{Items []ResourceCard;Total int}{}
	responseJSON(t,frontendRequest(h,"GET","/api/admin/resources?status=unpublished&category=Batch%20category&kind=image","",cookie),&filtered)
	found=false
	for _,item:=range filtered.Items{if item.ID==id&&item.Category=="Batch category"&&!item.Published{found=true}}
	if !found{t.Fatalf("batch change missing from filtered list: total=%d items=%+v",filtered.Total,filtered.Items)}
	w=frontendRequest(h,"PATCH","/api/admin/categories/Batch%20category",`{"name":"Renamed category"}`,nil)
	if w.Code!=401{t.Fatalf("unauthenticated category rename: %d",w.Code)}
	w=frontendRequest(h,"PATCH","/api/admin/categories/Batch%20category",`{"name":"Renamed category"}`,cookie)
	if w.Code!=410{t.Fatalf("legacy rename should be retired: %d %s",w.Code,w.Body.String())}
	w=frontendRequest(h,"PATCH",fmt.Sprintf("/api/admin/category-tree/%d",second),fmt.Sprintf(`{"name":"Renamed category","parent_id":%d}`,root),cookie)
	if w.Code!=200{t.Fatalf("category rename: %d %s",w.Code,w.Body.String())}
	var renamed string
	if err:=a.db.QueryRow(ctx,`SELECT name FROM categories WHERE id=$1`,second).Scan(&renamed);err!=nil||renamed!="Renamed category"{t.Fatalf("category rename not persisted: %q %v",renamed,err)}
	filtered=struct{Items []ResourceCard;Total int}{}
	responseJSON(t,frontendRequest(h,"GET","/api/admin/resources?status=unpublished&category=Renamed%20category&kind=image","",cookie),&filtered)
	found=false
	for _,item:=range filtered.Items{if item.ID==id&&item.Category=="Renamed category"&&!item.Published{found=true}}
	if !found{t.Fatal("renamed category is not reflected in filtered resources")}
	for _, endpoint:=range []string{"/api/admin/me","/api/admin/drive/status","/api/admin/sync/status","/api/admin/performance","/api/admin/resources","/api/admin/categories"} {
		w=frontendRequest(h,"GET",endpoint,"",cookie)
		if w.Code!=200 {t.Fatalf("%s: %d %s",endpoint,w.Code,w.Body.String())}
	}
	w=frontendRequest(h,"PATCH","/api/admin/resources/"+id,`{"title":"Updated","description":"Updated description","category_ids":[],"published":false,"featured":false}`,cookie)
	if w.Code!=200 {t.Fatalf("update: %d %s",w.Code,w.Body.String())}
	w=frontendRequest(h,"GET","/resources/"+slug,"",nil)
	if w.Code!=404 || !strings.Contains(w.Body.String(),`id="app"`) || strings.Contains(w.Body.String(),"Updated description") {t.Fatal("unpublished resource page leaks metadata or has wrong status")}
	w=frontendRequest(h,"GET","/api/public/resources/"+slug,"",nil)
	if w.Code!=404 {t.Fatal("unpublished resource API is accessible")}
	w=frontendRequest(h,"GET",thumbURL,"",nil)
	if w.Code!=404 || w.Header().Get("Cache-Control")!="private, no-store" {t.Fatal("unpublished thumbnail must not be cached")}
	previewPath := "/api/admin/resources/"+id
	w=frontendRequest(h,"GET",previewPath,"",nil)
	if w.Code!=401 || w.Header().Get("Cache-Control")!="private, no-store" {t.Fatal("private preview must require authentication and must not be cached")}
	w=frontendRequest(h,"GET",previewPath,"",cookie)
	if w.Header().Get("Cache-Control")!="private, no-store" {t.Fatal("private preview must not be cached")}
	var preview ResourceDetail
	responseJSON(t,w,&preview)
	if preview.ID!=id || preview.Published || preview.Title!="Updated" || len(preview.Assets)!=1 {t.Fatalf("private preview mismatch: %+v",preview)}
	adminMedia := "/api/admin/assets/"+preview.Assets[0].ID+"/content"
	if preview.Assets[0].ContentURL!=adminMedia || preview.Assets[0].ThumbnailURL!=adminMedia+"?thumbnail=1" || preview.CoverURL!=adminMedia+"?thumbnail=1" {t.Fatal("private preview returned incorrect media URLs")}
	if preview.Views!=detail.Views {t.Fatal("private preview incremented public views")}
	w=frontendRequest(h,"GET",adminMedia,"",nil)
	if w.Code!=401 {t.Fatal("private media is accessible without admin authentication")}
	w=frontendRequest(h,"GET",adminMedia,"",cookie)
	if w.Code!=http.StatusServiceUnavailable {t.Fatalf("admin preview should pass publication check and reach storage lookup: %d",w.Code)}
	w=frontendRequest(h,"GET","/api/admin/resources/"+randomUUID(),"",cookie)
	if w.Code!=404 {t.Fatal("missing resource preview should return 404")}
	w=frontendRequest(h,"POST","/api/admin/logout","{}",cookie)
	if w.Code!=200 {t.Fatal("logout failed")}
	w=frontendRequest(h,"GET","/api/admin/me","",cookie)
	if w.Code!=401 {t.Fatal("logged-out session remains valid")}
	for _, endpoint := range []string{previewPath, adminMedia, adminMedia+"?thumbnail=1"} {
		w=frontendRequest(h,"GET",endpoint,"",cookie)
		if w.Code!=401 || w.Header().Get("Cache-Control")!="private, no-store" {t.Fatalf("logged-out private preview remains accessible: %s",endpoint)}
	}
}
