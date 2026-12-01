package app

import (
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestThumbnailCacheBounded(t *testing.T) {
 var c thumbnailCache
 for i:=0;i<40;i++ {c.put(thumbEntry{key:string(rune(i+65)),data:make([]byte,thumbnailMaxSize),expires:time.Now().Add(time.Hour)})}
 if c.size()>thumbnailBudget {t.Fatal("cache exceeded limit")}
 if _,ok:=c.get("A");ok {t.Fatal("oldest entry not evicted")}
 c.put(thumbEntry{key:"expired",data:[]byte{1},expires:time.Now().Add(-time.Second)})
 if _,ok:=c.get("expired");ok {t.Fatal("expired entry served")}
 c.clear()
 if c.size()!=0 {t.Fatal("clear failed")}
}
func TestThumbnailCachePolicy(t *testing.T) {
 if got:=thumbnailCacheControl(true,true);got!="private, no-store"{t.Fatal(got)}
 if got:=thumbnailCacheControl(false,false);got!="private, no-cache"{t.Fatal(got)}
 if got:=thumbnailCacheControl(false,true);!strings.Contains(got,"s-maxage=300") || !strings.Contains(got,"max-age=0"){t.Fatal(got)}
 if got:=publicThumbnailURL("resource","asset");got!="/api/public/thumbnails/resource/asset"{t.Fatal(got)}
}
func TestCanonicalThumbnailPath(t *testing.T) {
 const resourceID = "11111111-1111-1111-1111-111111111111"
 const assetID = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
 for _, tc := range []struct{path, id string; valid bool}{
  {publicThumbnailURL(resourceID,assetID),assetID,true},
  {publicThumbnailURL(resourceID,strings.ToUpper(assetID)),strings.ToUpper(assetID),false},
  {publicThumbnailURL(resourceID,assetID)+"?v=1",assetID,false},
  {publicThumbnailPrefix+resourceID+"/%61"+assetID[1:],assetID,false},
 } {
  req:=httptest.NewRequest("GET",tc.path,nil)
  req.SetPathValue("resource",resourceID);req.SetPathValue("id",tc.id)
  if canonicalThumbnailPath(req)!=tc.valid{t.Fatalf("wrong canonical status: %s",tc.path)}
 }
}
func TestPageParams(t *testing.T) {
 for _,tc:=range []struct{query string; limit,offset int}{
 {"",30,0},{"?limit=24&offset=48",24,48},{"?limit=500&offset=-1",30,0},
 } { l,o:=pageParams(httptest.NewRequest("GET","/"+tc.query,nil),30);if l!=tc.limit||o!=tc.offset {t.Fatalf("unexpected pagination %d %d",l,o)} }
}
