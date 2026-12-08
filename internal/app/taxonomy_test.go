package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestTaxonomyIDValidation(t *testing.T) {
	for _,tt:=range []struct{ids []int64;want bool}{
		{nil,false},{[]int64{},true},{[]int64{1,2},true},{[]int64{1,1},false},{[]int64{-1},false},{[]int64{0},false},
		{make([]int64,101),false},
	} {
		if got:=validTaxonomyIDs(tt.ids);got!=tt.want {t.Errorf("validTaxonomyIDs(%v)=%v want %v",tt.ids,got,tt.want)}
	}
}

func TestTaxonomyPostgreSQLIntegration(t *testing.T) {
	dsn:=os.Getenv("MEDIA_HUB_TEST_DATABASE_URL")
	if dsn=="" {t.Skip("dedicated test database not configured")}
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	a,err:=New(ctx,Config{DatabaseURL:dsn,AdminPassword:"taxonomy-integration-password",SessionDays:1,EncryptionKey:make([]byte,32)})
	if err!=nil {t.Fatal(err)}
	defer a.Close()
	h:=a.Handler()
	resource:=randomUUID()
	_,err=a.db.Exec(ctx,`INSERT INTO resources(id,source_id,slug,title,category,published) VALUES($1,$2,$2,'Taxonomy test','obsolete-fixture-category',true)`,resource,"taxonomy-"+resource)
	if err!=nil {t.Fatal(err)}
	var root,leaf,leaf2 int64
	defer func(){
		cleanup:=context.Background()
		_,_=a.db.Exec(cleanup,`DELETE FROM resources WHERE id=$1`,resource)
		_,_=a.db.Exec(cleanup,`DELETE FROM categories WHERE id=ANY($1::bigint[])`,[]int64{leaf,leaf2})
		_,_=a.db.Exec(cleanup,`DELETE FROM categories WHERE id=$1`,root)
	}()
	login:=frontendRequest(h,"POST","/api/admin/login",`{"password":"taxonomy-integration-password"}`,nil)
	if login.Code!=200 {t.Fatalf("login %d: %s",login.Code,login.Body.String())}
	var cookie *http.Cookie
	for _,c:=range login.Result().Cookies(){if c.Name==sessionCookieName{cookie=c}}
	if cookie==nil{t.Fatal("missing session")}
	request:=func(method,path,body string,want int) {
		t.Helper()
		w:=frontendRequest(h,method,path,body,cookie)
		if w.Code!=want {t.Fatalf("%s %s: got %d want %d: %s",method,path,w.Code,want,w.Body.String())}
	}
	create:=func(name string,parent *int64)int64{
		t.Helper()
		body,_:=json.Marshal(map[string]any{"name":name,"parent_id":parent})
		w:=frontendRequest(h,"POST","/api/admin/category-tree",string(body),cookie)
		if w.Code!=201 {t.Fatalf("create category %d: %s",w.Code,w.Body.String())}
		var result struct{ID int64 `json:"id"`}
		if err:=json.Unmarshal(w.Body.Bytes(),&result);err!=nil||result.ID<=0 {t.Fatalf("create response %s",w.Body.String())}
		return result.ID
	}
	root=create("root-"+resource,nil)
	leaf=create("leaf-a",&root)
	leaf2=create("leaf-b",&root)
	request("POST","/api/admin/category-tree",fmt.Sprintf(`{"name":"third level","parent_id":%d}`,leaf),409)
	request("POST","/api/admin/category-tree",fmt.Sprintf(`{"name":"leaf-a","parent_id":%d}`,root),409)
	path:="/api/admin/resources/"+resource+"/categories"
	if w:=frontendRequest(h,"GET",path,"",nil);w.Code!=401{t.Fatalf("unauthenticated selection returned %d",w.Code)}
	request("PUT",path,fmt.Sprintf(`{"category_ids":[%d]}`,root),400)
	request("PUT",path,fmt.Sprintf(`{"category_ids":[%d,%d]}`,leaf,leaf),400)
	request("PUT",path,fmt.Sprintf(`{"category_ids":[%d,%d]}`,leaf,leaf2),200)
	var ids struct{CategoryIDs []int64 `json:"category_ids"`}
	responseJSON(t,frontendRequest(h,"GET",path,"",cookie),&ids)
	if len(ids.CategoryIDs)!=2 {t.Fatalf("expected two categories, got %v",ids.CategoryIDs)}
	for _,category:=range []int64{root,leaf,leaf2}{
		var list struct{Items []ResourceCard;Total int}
		responseJSON(t,frontendRequest(h,"GET",fmt.Sprintf("/api/public/resources?category_id=%d",category),"",nil),&list)
		if list.Total!=1||len(list.Items)!=1||list.Items[0].ID!=resource||len(list.Items[0].CategoryIDs)!=2{
			t.Fatalf("category filter %d duplicated or missed resource: %+v",category,list)
		}
	}
	for _,filter:=range []string{"category=obsolete-fixture-category","q=obsolete-fixture-category"} {
		var stale struct{Items []ResourceCard;Total int}
		responseJSON(t,frontendRequest(h,"GET","/api/public/resources?"+filter,"",nil),&stale)
		if stale.Total!=0 {t.Fatalf("stale legacy category matched public %s",filter)}
	}
	var tree struct{Items []taxonomyCategory}
	responseJSON(t,frontendRequest(h,"GET","/api/public/category-tree","",nil),&tree)
	for _,c:=range tree.Items{if c.ID==root&&c.Count!=1{t.Fatalf("root count not deduplicated: %d",c.Count)}}
	request("DELETE",fmt.Sprintf("/api/admin/category-tree/%d",leaf),"",409)
	request("PATCH","/api/admin/resources/batch",fmt.Sprintf(`{"ids":["%s"],"category_ids":[%d],"category_mode":"remove"}`,resource,leaf),200)
	responseJSON(t,frontendRequest(h,"GET",path,"",cookie),&ids)
	if len(ids.CategoryIDs)!=1||ids.CategoryIDs[0]!=leaf2{t.Fatalf("batch remove failed: %+v",ids)}
	request("PATCH","/api/admin/resources/batch",fmt.Sprintf(`{"ids":["%s"],"category_ids":[%d],"category_mode":"add"}`,resource,root),400)
	responseJSON(t,frontendRequest(h,"GET",path,"",cookie),&ids)
	if len(ids.CategoryIDs)!=1||ids.CategoryIDs[0]!=leaf2{t.Fatal("invalid batch changed associations")}
	request("PATCH",fmt.Sprintf("/api/admin/category-tree/%d",leaf2),fmt.Sprintf(`{"name":"leaf-b renamed","parent_id":%d,"enabled":false}`,root),200)
	var publicList struct{Items []ResourceCard;Total int}
	responseJSON(t,frontendRequest(h,"GET",fmt.Sprintf("/api/public/resources?category_id=%d",leaf2),"",nil),&publicList)
	if publicList.Total!=0{t.Fatal("disabled category is visible")}
	request("PUT",path,`{"category_ids":[]}`,200)
	request("DELETE",fmt.Sprintf("/api/admin/category-tree/%d",leaf2),"",200)
	request("DELETE",fmt.Sprintf("/api/admin/category-tree/%d",leaf),"",200)
	request("DELETE",fmt.Sprintf("/api/admin/category-tree/%d",root),"",200)
}

func TestTaxonomyLegacyMigration(t *testing.T) {
	dsn:=os.Getenv("MEDIA_HUB_TEST_DATABASE_URL")
	if dsn=="" {t.Skip("dedicated test database not configured")}
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	a,err:=New(ctx,Config{DatabaseURL:dsn})
	if err!=nil {t.Fatal(err)}
	defer a.Close()
	tx,err:=a.db.Begin(ctx)
	if err!=nil{t.Fatal(err)}
	defer tx.Rollback(ctx)
	id:=randomUUID()
	legacy:="legacy-"+id
	_,err=tx.Exec(ctx,`INSERT INTO resources(id,source_id,slug,title,category) VALUES($1,$2,$2,'Legacy fixture',$3)`,id,id,legacy)
	if err!=nil{t.Fatal(err)}
	if _,err=tx.Exec(ctx,`DELETE FROM app_settings WHERE key='migration.taxonomy.v1'`);err!=nil{t.Fatal(err)}
	schema,err:=embedded.ReadFile("schema.sql")
	if err!=nil{t.Fatal(err)}
	if _,err=tx.Exec(ctx,string(schema));err!=nil{t.Fatal(err)}
	var count int
	err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=$1 AND c.name=$2 AND p.name='原有分类'`,id,legacy).Scan(&count)
	if err!=nil||count!=1{t.Fatalf("legacy migration failed: %d %v",count,err)}
	if _,err=tx.Exec(ctx,`DELETE FROM resource_categories WHERE resource_id=$1`,id);err!=nil{t.Fatal(err)}
	if _,err=tx.Exec(ctx,string(schema));err!=nil{t.Fatal(err)}
	err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM resource_categories WHERE resource_id=$1`,id).Scan(&count)
	if err!=nil||count!=0{t.Fatalf("migration repopulated a cleared category: %d %v",count,err)}
}
