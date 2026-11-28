package main
import ("testing";"net/http/httptest";"strings")
func TestDriveBridgeRejectsForeignOrigin(t *testing.T){
 r:=httptest.NewRequest("POST","http://"+addr+"/drive/status?user=11111111-1111-1111-1111-111111111111",nil)
 r.Header.Set("X-Printei-Drive","1");r.Header.Set("Origin","https://example.com")
 w:=httptest.NewRecorder();driveBridge(w,r);if w.Code!=403{t.Fatalf("foreign origin accepted: %d",w.Code)}
}
func TestDriveRejectsInvalidAccountAndCredentials(t *testing.T){
 for _,c:=range []struct{user,body string}{{"../outside","{}"},{"11111111-1111-1111-1111-111111111111",`{"installed":{"client_id":"wrong","client_secret":"secret"}}`}}{
 r:=httptest.NewRequest("POST","http://"+addr+"/drive/connect?user="+c.user,strings.NewReader(c.body));r.Header.Set("X-Printei-Drive","1");r.Header.Set("Origin",origin)
 w:=httptest.NewRecorder();driveBridge(w,r);if w.Code!=400{t.Fatalf("invalid configuration accepted: %d",w.Code)}
 }
}
func TestDriveRandomPKCE(t *testing.T){a,e:=driveRandom();b,f:=driveRandom();if e!=nil||f!=nil||len(a)!=43||a==b{t.Fatal("invalid random PKCE value")}}
