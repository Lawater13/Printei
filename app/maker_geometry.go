package main

import (
 "archive/zip"
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "sync"
 "time"
)

var makerSession struct{ sync.Mutex; token string }
var makerID=regexp.MustCompile("^[0-9]{1,12}$")
var makerModelID=regexp.MustCompile("^[A-Za-z0-9_-]{1,100}$")

func makerRequest(r *http.Request, method, path string, body io.Reader, token string)(*http.Response,error){
 req,e:=http.NewRequestWithContext(r.Context(),method,"https://api.bambulab.com/v1/"+path,body)
 if e!=nil{return nil,e}
 req.Header.Set("Accept","application/json")
 if body!=nil{req.Header.Set("Content-Type","application/json")}
 if token!=""{req.Header.Set("Authorization","Bearer "+token)}
 return (&http.Client{Timeout:35*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}).Do(req)
}
func makerAuth(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Maker")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
 w.Header().Set("Cache-Control","no-store")
 var in struct{Email string; Code string; Action string}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&in)!=nil{fail(w,errors.New("Dados inválidos."));return}
 if in.Action=="logout"{makerSession.Lock();makerSession.token="";makerSession.Unlock();reply(w,map[string]bool{"ok":true});return}
 in.Email=strings.TrimSpace(in.Email)
 if len(in.Email)>254||!strings.Contains(in.Email,"@"){fail(w,errors.New("Informe seu e-mail Bambu Lab."));return}
 path:="user-service/user/sendemail/code"; payload:=map[string]string{"email":in.Email,"type":"codeLogin"}
 if in.Action=="login"{if !regexp.MustCompile("^[0-9]{6}$").MatchString(in.Code){fail(w,errors.New("Informe o código de seis dígitos."));return};path="user-service/user/login";payload=map[string]string{"account":in.Email,"code":in.Code}}else if in.Action!="send"{fail(w,errors.New("Ação inválida."));return}
 b,_:=json.Marshal(payload);res,e:=makerRequest(r,"POST",path,bytes.NewReader(b),"");if e!=nil{fail(w,errors.New("Bambu Cloud indisponível."));return};defer res.Body.Close()
 var d map[string]any
 if res.StatusCode!=200||json.NewDecoder(io.LimitReader(res.Body,1<<20)).Decode(&d)!=nil{fail(w,errors.New("Bambu Cloud não confirmou a solicitação."));return}
 if in.Action=="login"{t:=makerText(d["accessToken"]);if t==""||len(t)>16000||strings.ContainsAny(t,"\r\n"){fail(w,errors.New("Login não confirmado. Verifique o código ou outro fator de autenticação."));return};makerSession.Lock();makerSession.token=t;makerSession.Unlock()}else if c,ok:=d["code"];ok&&c!=nil&&makerText(c)!="0"&&makerText(c)!="200"&&makerNum(c)!=0&&makerNum(c)!=200{fail(w,errors.New("Código não solicitado pela Bambu."));return}
 reply(w,map[string]bool{"ok":true})
}
func makerGeometry(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Maker")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
 w.Header().Set("Cache-Control","no-store")
 var in struct{URL string; Profile string}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&in)!=nil{fail(w,errors.New("Dados inválidos."));return}
 u,e:=url.Parse(in.URL);if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Host!="makerworld.com"&&u.Host!="www.makerworld.com"){fail(w,errors.New("Link MakerWorld inválido."));return}
 m:=makerPath.FindStringSubmatch(u.Path);if len(m)!=2{fail(w,errors.New("Modelo inválido."));return}
 if in.Profile==""{in.Profile=u.Query().Get("profileId");if in.Profile==""{v,_:=url.ParseQuery(u.Fragment);in.Profile=v.Get("profileId")}}
 if !makerID.MatchString(in.Profile){fail(w,errors.New("Reimporte o link e selecione um perfil de impressão."));return}
 makerSession.Lock();token:=makerSession.token;makerSession.Unlock()
 if token==""{w.WriteHeader(401);reply(w,map[string]string{"error":"Entre na sua conta Bambu Lab para baixar o modelo 3D."});return}
 res,e:=makerRequest(r,"GET","design-service/design/"+m[1],nil,"");if e!=nil{fail(w,errors.New("Modelo indisponível."));return}
 var d map[string]any;decode:=json.NewDecoder(io.LimitReader(res.Body,8<<20)).Decode(&d);res.Body.Close()
 if res.StatusCode!=200||decode!=nil{fail(w,errors.New("Modelo indisponível."));return}
 if x,ok:=d["data"].(map[string]any);ok{d=x}
 model:=makerText(d["modelId"])
 // Match either identifier used by MakerWorld, but only within the requested design.
 instances,_:=d["instances"].([]any);instanceID,profileID:="",""
 numericID:=func(v any)string{if s:=makerText(v);makerID.MatchString(s){return s};if n:=makerNum(v);n>0{return fmt.Sprintf("%.0f",n)};return ""}
 for _,v:=range instances{if row,ok:=v.(map[string]any);ok{ i,p:=numericID(row["id"]),numericID(row["profileId"]);if in.Profile==i||in.Profile==p{instanceID=i;profileID=p;break}}}
 if instanceID==""{fail(w,errors.New("O perfil escolhido não consta neste modelo. Atualize os perfis."));return}
 const max=100<<20
 paths:=[]string{"design-service/instance/"+instanceID+"/f3mf?type=download"}
 if profileID==""{profileID=in.Profile}
 if makerModelID.MatchString(model){paths=append(paths,"iot-service/api/user/profile/"+profileID+"?model_id="+url.QueryEscape(model))}
 var raw []byte;var diagnostics []string;authFailed:=false
 for index,path:=range paths{
  response,err:=makerRequest(r,"GET",path,nil,token);if err!=nil{diagnostics=append(diagnostics,fmt.Sprintf("rota %d: conexão",index+1));continue}
  status:=response.StatusCode
  body,err:=io.ReadAll(io.LimitReader(response.Body,max+1));response.Body.Close()
  if status==401||status==403{authFailed=true}
  if status!=200||err!=nil||len(body)>max{diagnostics=append(diagnostics,fmt.Sprintf("rota %d: HTTP %d",index+1,status));continue}
  if len(body)>=4&&bytes.Equal(body[:4],[]byte{'P','K',3,4}){raw=body;break}
  var grant map[string]any;if json.Unmarshal(body,&grant)!=nil{diagnostics=append(diagnostics,fmt.Sprintf("rota %d: resposta inválida",index+1));continue}
  if x,ok:=grant["data"].(map[string]any);ok{grant=x}
  link:=makerText(grant["url"]);if link==""{link=makerText(grant["downloadUrl"])}
  signed,err:=url.Parse(link)
  if err!=nil||!makerGeometryDownloadHost(signed){diagnostics=append(diagnostics,fmt.Sprintf("rota %d: URL ausente ou não autorizada",index+1));continue}
  req,err:=http.NewRequestWithContext(r.Context(),"GET",signed.String(),nil);if err!=nil{continue}
  download,err:=(&http.Client{Timeout:120*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{if len(via)>3||!makerGeometryDownloadHost(req.URL){return errors.New("Redirecionamento não autorizado")};return nil}}).Do(req)
  if err!=nil{diagnostics=append(diagnostics,fmt.Sprintf("rota %d: conexão CDN",index+1));continue}
  body,err=io.ReadAll(io.LimitReader(download.Body,max+1));download.Body.Close()
  if download.StatusCode!=200||err!=nil||len(body)>max{diagnostics=append(diagnostics,fmt.Sprintf("rota %d: CDN HTTP %d",index+1,download.StatusCode));continue}
  raw=body;break
 }
 if len(raw)==0{msg:="MakerWorld: "+strings.Join(diagnostics,"; ");if authFailed{w.WriteHeader(401);reply(w,map[string]string{"error":msg+". Confira a autorização da conta."});return};fail(w,errors.New(msg));return}
 z,e:=zip.NewReader(bytes.NewReader(raw),int64(len(raw)));if e!=nil{fail(w,errors.New("O download não é um 3MF válido."));return}
 found:=false;for _,f:=range z.File{if strings.HasSuffix(strings.ToLower(f.Name),".model"){found=true;break}}
 if !found{fail(w,errors.New("Arquivo sem geometria 3D."));return}
 w.Header().Set("Content-Type","application/octet-stream");_,_=w.Write(raw)
}

func makerGeometryDownloadHost(u *url.URL)bool{
 if u==nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""{return false}
 h:=strings.ToLower(u.Hostname())
 for _,domain:=range []string{"bblmw.com","bblcdn.com","makerworldcdn.com","bambulabcdn.com"}{if h==domain||strings.HasSuffix(h,"."+domain){return true}}
 return false
}
