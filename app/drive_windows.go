package main

import (
 "bytes"
 "crypto/rand"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strings"
 "strconv"
 "sync"
 "time"
 "golang.org/x/sys/windows"
)

const driveClientID = "245632054663-m655a1hd01r4nkr8gbga107a0191asgl.apps.googleusercontent.com"
const driveEmail = "printeihub.oficial@gmail.com"
const driveScope = "https://www.googleapis.com/auth/drive.file"
const driveAPI = "https://www.googleapis.com/drive/v3"
const driveMax = 500 << 20
const driveBudget int64 = 10000000000
var driveUploadMu sync.Mutex
var driveTokenClient = &http.Client{Timeout: 30*time.Second, CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
var driveClient = &http.Client{Timeout: 20*time.Minute, CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
var driveUUID = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")
var driveProject = regexp.MustCompile("^[a-zA-Z0-9-]{1,100}$")
var driveID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,200}$")
type driveCredentials struct { Secret string; Refresh string; Access string; Expiry time.Time }
type driveToken struct { Access string; Refresh string; Expires int }
var driveMu sync.Mutex
var drivePending = map[string]bool{}
var driveMessage = map[string]string{}
var driveSessions = map[string]driveCredentials{}

func driveRandom()(string,error){b:=make([]byte,32);if _,e:=rand.Read(b);e!=nil{return "",e};return base64.RawURLEncoding.EncodeToString(b),nil}
func driveFile(user string)string{return filepath.Join(filepath.Dir(uiDir),"drive-"+user+".dat")}
func driveLoad(user string)driveCredentials{
 if c,ok:=driveSessions[user];ok{return c}
 var c driveCredentials
 b,e:=os.ReadFile(driveFile(user));if e==nil&&len(b)<65536{if plain,e:=printerDPAPI(b,false);e==nil{_ = json.Unmarshal(plain,&c)}}
 driveSessions[user]=c;return c
}
func driveSave(user string,c driveCredentials)error{
 b,e:=json.Marshal(c);if e!=nil{return e};b,e=printerDPAPI(b,true);if e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(uiDir),"drive-*.tmp");if e!=nil{return e};defer os.Remove(f.Name())
 _,e=f.Write(b);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
 from,e:=windows.UTF16PtrFromString(f.Name());if e!=nil{return e};to,e:=windows.UTF16PtrFromString(driveFile(user));if e!=nil{return e}
 if e=windows.MoveFileEx(from,to,windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH);e!=nil{return e};driveSessions[user]=c;return nil
}
func driveTokenRequest(values url.Values)(driveToken,error){
 var t driveToken
 r,e:=driveTokenClient.PostForm("https://oauth2.googleapis.com/token",values);if e!=nil{return t,errors.New("Falha ao conectar ao Google")};defer r.Body.Close()
 var raw struct{Access string;Refresh string;Expires int;Error string}
 var m map[string]json.RawMessage
 if json.NewDecoder(io.LimitReader(r.Body,65536)).Decode(&m)!=nil||r.StatusCode!=200{return t,errors.New("Autorização Google recusada ou expirada. Reconecte o Drive.")}
 _=json.Unmarshal(m["access_token"],&raw.Access);_=json.Unmarshal(m["refresh_token"],&raw.Refresh);_=json.Unmarshal(m["expires_in"],&raw.Expires)
 if raw.Access==""||raw.Expires<=0{return t,errors.New("Token inválido")}
 return driveToken{raw.Access,raw.Refresh,raw.Expires},nil
}
func driveAccess(user string)(string,error){
 driveMu.Lock();defer driveMu.Unlock()
 c:=driveLoad(user);if c.Refresh==""{return "",errors.New("Conecte o Google Drive primeiro")}
 if c.Access!=""&&time.Until(c.Expiry)>2*time.Minute{return c.Access,nil}
 t,e:=driveTokenRequest(url.Values{"client_id":{driveClientID},"client_secret":{c.Secret},"refresh_token":{c.Refresh},"grant_type":{"refresh_token"}});if e!=nil{return "",e}
 c.Access=t.Access;c.Expiry=time.Now().Add(time.Duration(t.Expires)*time.Second);if t.Refresh!=""{c.Refresh=t.Refresh}
 if e=driveSave(user,c);e!=nil{return "",errors.New("Não foi possível guardar a autorização local")};return c.Access,nil
}
func driveRequest(token,method,target string,body io.Reader,headers map[string]string,length int64)(*http.Response,error){
 q,e:=http.NewRequest(method,target,body);if e!=nil{return nil,e}
 q.Header.Set("Authorization","Bearer "+token);for k,v:=range headers{q.Header.Set(k,v)};if length>=0{q.ContentLength=length}
 r,e:=driveClient.Do(q);if e!=nil{return nil,errors.New("Falha de comunicação com Google Drive")}
 if r.StatusCode<200||r.StatusCode>=300{r.Body.Close();return nil,fmt.Errorf("Google Drive: HTTP %d",r.StatusCode)};return r,nil
}
type driveAbout struct { User struct{EmailAddress string}; StorageQuota struct{Limit string;Usage string;UsageInDrive string} }
func driveAccount(token string)(driveAbout,error){
 var a driveAbout
 r,e:=driveRequest(token,"GET",driveAPI+"/about?fields=user(emailAddress),storageQuota(limit,usage,usageInDrive)",nil,nil,-1);if e!=nil{return a,e};defer r.Body.Close()
 if e=json.NewDecoder(io.LimitReader(r.Body,65536)).Decode(&a);e!=nil{return a,e}
 if !strings.EqualFold(a.User.EmailAddress,driveEmail){return a,errors.New("Selecione a conta Google exclusiva do Printei")}
 return a,nil
}
func driveAvailable(a driveAbout)(int64,int64,error){
 usage,e:=strconv.ParseInt(a.StorageQuota.Usage,10,64);if e!=nil||usage<0{return 0,0,errors.New("Consumo do Google Drive indisponível")}
 limit,e:=strconv.ParseInt(a.StorageQuota.Limit,10,64);if e!=nil||limit<=0{return 0,0,errors.New("Limite do Google Drive indisponível")}
 if limit>driveBudget{limit=driveBudget}
 free:=limit-usage;if free<0{free=0}
 return limit,free,nil
}
func driveConnect(user,secret string)error{
 state,e:=driveRandom();if e!=nil{return e};verifier,e:=driveRandom();if e!=nil{return e};digest:=sha256.Sum256([]byte(verifier))
 l,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{return e}
 redirect:="http://"+l.Addr().String()+"/callback"
 codes:=make(chan string,1)
 srv:=&http.Server{ReadHeaderTimeout:5*time.Second,Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"||r.URL.Path!="/callback"||r.Host!=l.Addr().String()||r.URL.Query().Get("state")!=state{http.Error(w,"Solicitação inválida",400);return}
  code:=r.URL.Query().Get("code");if len(code)>4096{code=""}
  select{case codes<-code:default:}
  w.Header().Set("Content-Type","text/plain; charset=utf-8");w.Header().Set("Cache-Control","no-store");_,_=io.WriteString(w,"Retorne ao Printei HUB para conferir a conexão.")
 })}
 p:=url.Values{"client_id":{driveClientID},"redirect_uri":{redirect},"response_type":{"code"},"scope":{driveScope},"state":{state},"code_challenge":{base64.RawURLEncoding.EncodeToString(digest[:])},"code_challenge_method":{"S256"},"access_type":{"offline"},"prompt":{"consent select_account"},"login_hint":{driveEmail}}
 driveMu.Lock();if drivePending[user]{driveMu.Unlock();l.Close();return errors.New("Autorização já em andamento")};drivePending[user]=true;driveMessage[user]="Autorize no navegador";driveMu.Unlock()
 go srv.Serve(l)
 shell:=exec.Command("rundll32.exe","url.dll,FileProtocolHandler","https://accounts.google.com/o/oauth2/v2/auth?"+p.Encode())
 if e=shell.Start();e!=nil{srv.Close();driveMu.Lock();delete(drivePending,user);driveMessage[user]="Não foi possível abrir o navegador";driveMu.Unlock();return e};go shell.Wait()
 go func(){
  defer srv.Close()
  var result error
  select{case code:=<-codes:
   if code==""{result=errors.New("Autorização cancelada")}else{
    t,e:=driveTokenRequest(url.Values{"client_id":{driveClientID},"client_secret":{secret},"code":{code},"code_verifier":{verifier},"redirect_uri":{redirect},"grant_type":{"authorization_code"}})
    if e!=nil{result=e}else if t.Refresh==""{result=errors.New("Google não retornou autorização persistente")}else if _,e=driveAccount(t.Access);e!=nil{result=e}else{
     driveMu.Lock();result=driveSave(user,driveCredentials{secret,t.Refresh,t.Access,time.Now().Add(time.Duration(t.Expires)*time.Second)});driveMu.Unlock()
    }
   }
  case <-time.After(5*time.Minute):result=errors.New("Autorização expirou")
  }
  driveMu.Lock();defer driveMu.Unlock();delete(drivePending,user);if result!=nil{driveMessage[user]=result.Error()}else{driveMessage[user]="Google Drive conectado"}
 }()
 return nil
}
func driveFolder(token,user string)(string,error){
 filter:="trashed = false and mimeType = 'application/vnd.google-apps.folder' and appProperties has { key='printeiUser' and value='"+user+"' }"
 p:=url.Values{"q":{filter},"fields":{"files(id),nextPageToken"},"pageSize":{"100"}}
 r,e:=driveRequest(token,"GET",driveAPI+"/files?"+p.Encode(),nil,nil,-1);if e!=nil{return "",e}
 var list struct{Files []struct{ID string};NextPageToken string}
 e=json.NewDecoder(io.LimitReader(r.Body,65536)).Decode(&list);r.Body.Close();if e!=nil{return "",e}
 if len(list.Files)>0&&driveID.MatchString(list.Files[0].ID){return list.Files[0].ID,nil}
 b,_:=json.Marshal(map[string]any{"name":"Printei HUB - Projetos 3D","mimeType":"application/vnd.google-apps.folder","appProperties":map[string]string{"printeiUser":user}})
 r,e=driveRequest(token,"POST",driveAPI+"/files?fields=id",bytes.NewReader(b),map[string]string{"Content-Type":"application/json"},int64(len(b)));if e!=nil{return "",e};defer r.Body.Close()
 var f struct{ID string};if json.NewDecoder(r.Body).Decode(&f)!=nil||!driveID.MatchString(f.ID){return "",errors.New("Pasta Google inválida")};return f.ID,nil
}
func driveBridge(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Drive")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
 user:=r.URL.Query().Get("user");if !driveUUID.MatchString(user){fail(w,errors.New("Conta Printei inválida"));return}
 switch r.URL.Path{
 case "/drive/connect":
  // Decode Google's snake_case credential names explicitly.
  var cfg struct{Installed struct{ID string `json:"client_id"`;Secret string `json:"client_secret"`}}
  if json.NewDecoder(http.MaxBytesReader(w,r.Body,32768)).Decode(&cfg)!=nil||cfg.Installed.ID!=driveClientID||cfg.Installed.Secret==""||len(cfg.Installed.Secret)>2048{fail(w,errors.New("Selecione o JSON OAuth Desktop do Printei"));return}
  if e:=driveConnect(user,cfg.Installed.Secret);e!=nil{fail(w,e);return};reply(w,map[string]bool{"pending":true});return
 case "/drive/status":
  driveMu.Lock();pending:=drivePending[user];msg:=driveMessage[user];c:=driveLoad(user);driveMu.Unlock()
  out:=map[string]any{"connected":false,"pending":pending,"message":msg}
  if !pending&&c.Refresh!=""{if t,e:=driveAccess(user);e==nil{if a,e:=driveAccount(t);e==nil{out["connected"]=true;out["email"]=a.User.EmailAddress;out["quota"]=a.StorageQuota;if limit,free,qe:=driveAvailable(a);qe==nil{out["budget"]=map[string]int64{"limit":limit,"free":free}}else{out["message"]=qe.Error()}}else{out["message"]=e.Error()}}else{out["message"]=e.Error()}}
  reply(w,out);return
 case "/drive/upload","/drive/download":
 default:http.NotFound(w,r);return
 }
 project:=r.URL.Query().Get("project");revision:=r.URL.Query().Get("revision")
 if !driveProject.MatchString(project)||!driveUUID.MatchString(revision){fail(w,errors.New("Projeto inválido"));return}
 token,e:=driveAccess(user);if e!=nil{fail(w,e);return}
 path:=user+"/"+project+"/"+revision
 if r.URL.Path=="/drive/upload"{
  name:=r.URL.Query().Get("name");size:=r.ContentLength
  if size<=0||size>driveMax||projectExtension(name)==""||len(name)>255||strings.ContainsAny(name,"/\\"){fail(w,errors.New("Arquivo inválido ou maior que 500 MB"));return}
  driveUploadMu.Lock();defer driveUploadMu.Unlock()
  account,e:=driveAccount(token);if e!=nil{fail(w,e);return}
  _,free,e:=driveAvailable(account);if e!=nil{fail(w,e);return}
  if size>free{fail(w,errors.New("Espaço insuficiente no limite de 10 GB do Printei. Libere espaço no Google Drive."));return}
  folder,e:=driveFolder(token,user);if e!=nil{fail(w,e);return}
  meta,_:=json.Marshal(map[string]any{"name":name,"parents":[]string{folder},"appProperties":map[string]string{"printeiPath":path}})
  start,e:=driveRequest(token,"POST","https://www.googleapis.com/upload/drive/v3/files?uploadType=resumable&fields=id,size",bytes.NewReader(meta),map[string]string{"Content-Type":"application/json","X-Upload-Content-Type":"application/octet-stream","X-Upload-Content-Length":fmt.Sprint(size)},int64(len(meta)));if e!=nil{fail(w,e);return}
  location:=start.Header.Get("Location");start.Body.Close();u,e:=url.Parse(location)
  if e!=nil||u.Scheme!="https"||u.Host!="www.googleapis.com"||u.User!=nil||!strings.HasPrefix(u.Path,"/upload/drive/"){fail(w,errors.New("Sessão de upload inválida"));return}
  h:=sha256.New();body:=io.TeeReader(http.MaxBytesReader(w,r.Body,driveMax),h)
  done,e:=driveRequest(token,"PUT",location,body,map[string]string{"Content-Type":"application/octet-stream","Content-Range":fmt.Sprintf("bytes 0-%d/%d",size-1,size)},size);if e!=nil{fail(w,e);return};defer done.Body.Close()
  var f struct{ID string;Size string};if json.NewDecoder(io.LimitReader(done.Body,65536)).Decode(&f)!=nil||!driveID.MatchString(f.ID)||f.Size!=fmt.Sprint(size){fail(w,errors.New("Upload não confirmado"));return}
  reply(w,map[string]any{"id":f.ID,"size":size,"sha256":hex.EncodeToString(h.Sum(nil))});return
 }
 id:=r.URL.Query().Get("id");if !driveID.MatchString(id){fail(w,errors.New("Referência Drive inválida"));return}
 info,e:=driveRequest(token,"GET",driveAPI+"/files/"+id+"?fields=id,size,trashed,appProperties",nil,nil,-1);if e!=nil{fail(w,e);return}
 var f struct{ID string;Size string;Trashed bool;AppProperties map[string]string}
 e=json.NewDecoder(io.LimitReader(info.Body,65536)).Decode(&f);info.Body.Close()
 var size int64;_,scanErr:=fmt.Sscan(f.Size,&size)
 if e!=nil||scanErr!=nil||f.Trashed||f.ID!=id||f.AppProperties["printeiPath"]!=path||size<=0||size>driveMax{fail(w,errors.New("Arquivo Drive não corresponde à revisão"));return}
 media,e:=driveRequest(token,"GET",driveAPI+"/files/"+id+"?alt=media",nil,nil,-1);if e!=nil{fail(w,e);return};defer media.Body.Close()
 w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Length",fmt.Sprint(size));_,_=io.CopyN(w,media.Body,size)
}
