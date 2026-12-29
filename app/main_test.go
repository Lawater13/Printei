package main
import("testing";"crypto/sha256";"encoding/hex";"strings";"net/http";"net/http/httptest";"encoding/json";"io")
func TestVersions(t *testing.T){
 for _,c:=range []struct{a,b string;want bool}{{"7.1","7.0",true},{"7.10","7.9",true},{"7.0","7.0",false},{"6.2","7.0",false},{"x","7.0",false}}{if newer(c.a,c.b)!=c.want{t.Errorf("newer(%q,%q)",c.a,c.b)}}
}
func TestManifest(t *testing.T){
 m:=manifest{Version:"7.1",URL:releasePrefix+"v7.1/Printei-V7.1-Portable.exe",SHA:strings.Repeat("a",64)}
 if e:=valid(m);e!=nil{t.Fatal(e)}
 m.URL=releasePrefix+"experimental-v7.1/Printei-V7.1-Experimental-Portable.exe";if valid(m)==nil{t.Fatal("experimental channel accepted")}
 m.URL="https://example.com/x.exe";if valid(m)==nil{t.Fatal("external host accepted")}
}
func TestHash(t *testing.T){
 b:=[]byte("MZtest");h:=sha256.Sum256(b);m:=manifest{SHA:hex.EncodeToString(h[:])}
 if verify(b,m)!=nil{t.Fatal("valid hash rejected")};if verify([]byte("MZchanged"),m)==nil{t.Fatal("invalid hash accepted")}
}

func TestUI(t *testing.T){
 html:="<!doctype html><html>teste</html>";h:=sha256.Sum256([]byte(html))
 p:=uiPackage{Version:"999999.999999",Core:version,Commit:strings.Repeat("a",40),SHA:hex.EncodeToString(h[:]),HTML:html}
 if !uiVerify(p){t.Fatal("valid interface rejected")}
 p.HTML+="changed";if uiVerify(p){t.Fatal("invalid interface accepted")}
 p.HTML=html;p.Core="6.0";if uiVerify(p){t.Fatal("incompatible core accepted")}
}

type updateTestTransport func(*http.Request)(*http.Response,error)
func (f updateTestTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestNewExecutableIsReportedAvailable(t *testing.T){
 oldClient,oldVersion:=client,version
 defer func(){client=oldClient;version=oldVersion}()
 version="8.204"
 client=&http.Client{Transport:updateTestTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Path!="/Lawater13/Printei/main/update.json"{t.Fatalf("Unexpected request: %s",r.URL)}
  body:=`{"version":"8.215","url":"https://github.com/Lawater13/Printei/releases/download/v8.215/Printei-V8.215-Portable.exe","sha256":"`+strings.Repeat("a",64)+`"}`
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil
 })}
 req:=httptest.NewRequest(http.MethodPost,origin+"/update/check",nil)
 req.Header.Set("X-Printei-Update","1")
 rec:=httptest.NewRecorder();serve(rec,req)
 var result struct{Available bool `json:"available"`; Version string `json:"version"`; Light bool `json:"light"`}
 if err:=json.Unmarshal(rec.Body.Bytes(),&result);err!=nil{t.Fatal(err)}
 if rec.Code!=200||!result.Available||result.Version!="8.215"||result.Light{t.Fatalf("Incorrect update response: %s",rec.Body.String())}
}
