package app

import (
 "net/http/httptest"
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
func TestPageParams(t *testing.T) {
 for _,tc:=range []struct{query string; limit,offset int}{
 {"",30,0},{"?limit=24&offset=48",24,48},{"?limit=500&offset=-1",30,0},
 } { l,o:=pageParams(httptest.NewRequest("GET","/"+tc.query,nil),30);if l!=tc.limit||o!=tc.offset {t.Fatalf("unexpected pagination %d %d",l,o)} }
}
