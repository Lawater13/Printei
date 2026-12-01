package main

import (
 "archive/zip"
 "bytes"
 "encoding/json"
 "errors"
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
 model:=makerText(d["modelId"]);if !makerModelID.MatchString(model){fail(w,errors.New("Identificador do modelo não disponível."));return}
 res,e=makerRequest(r,"GET","iot-service/api/user/profile/"+in.Profile+"?model_id="+url.QueryEscape(model),nil,token);if e!=nil{fail(w,errors.New("Download indisponível."));return}
 var grant map[string]any;decode=json.NewDecoder(io.LimitReader(res.Body,1<<20)).Decode(&grant);res.Body.Close()
 if res.StatusCode==401||res.StatusCode==403{w.WriteHeader(401);reply(w,map[string]string{"error":"A Bambu não autorizou o download. Confira sua sessão e permissões."});return}
 if res.StatusCode!=200||decode!=nil{fail(w,errors.New("O MakerWorld não liberou o arquivo."));return}
 if x,ok:=grant["data"].(map[string]any);ok{grant=x}
 signed,e:=url.Parse(makerText(grant["url"]));if e!=nil||signed.Scheme!="https"||signed.User!=nil||signed.Port()!=""||!(signed.Hostname()=="bblmw.com"||strings.HasSuffix(signed.Hostname(),".bblmw.com")||signed.Hostname()=="bblcdn.com"||strings.HasSuffix(signed.Hostname(),".bblcdn.com")){fail(w,errors.New("Endereço de download não reconhecido. Use o arquivo 3MF local."));return}
 req,e:=http.NewRequestWithContext(r.Context(),"GET",signed.String(),nil);if e!=nil{fail(w,errors.New("Download inválido."));return}
 res,e=(&http.Client{Timeout:120*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}).Do(req);if e!=nil{fail(w,errors.New("Falha no download da geometria."));return};defer res.Body.Close()
 if res.StatusCode!=200{fail(w,errors.New("Arquivo indisponível."));return}
 const max=100<<20
 raw,e:=io.ReadAll(io.LimitReader(res.Body,max+1));if e!=nil||len(raw)>max{fail(w,errors.New("Arquivo excede 100 MB ou não pôde ser baixado."));return}
 z,e:=zip.NewReader(bytes.NewReader(raw),int64(len(raw)));if e!=nil{fail(w,errors.New("O download não é um 3MF válido."));return}
 found:=false;for _,f:=range z.File{if strings.HasSuffix(strings.ToLower(f.Name),".model"){found=true;break}}
 if !found{fail(w,errors.New("Arquivo sem geometria 3D."));return}
 w.Header().Set("Content-Type","application/octet-stream");_,_=w.Write(raw)
}
