package main
import("archive/zip";"bytes";"encoding/json";"encoding/xml";"errors";"io";"net/http";"net/url";"regexp";"strconv";"strings";"time";"math")
var makerPath=regexp.MustCompile("^/(?:[a-zA-Z-]+/)?models/([0-9]{1,12})(?:-[^/]*)?/?$")
type makerProfile struct{ ID string `json:"id"`; Title string `json:"title"`; Printer string `json:"printer"`; Grams float64 `json:"grams"`; Seconds float64 `json:"seconds"`; Plates int `json:"plates"` }
type makerResult struct{Title string `json:"title"`; License string `json:"license"`; Cover string `json:"cover"`; Profiles []makerProfile `json:"profiles"`}
func makerNum(v any)float64{switch n:=v.(type){case float64:return n;case string:f,_:=strconv.ParseFloat(n,64);return f};return 0}
func makerText(v any)string{s,_:=v.(string);return s}
func makerValid(p makerProfile)bool{return p.Grams>0&&p.Grams<1000000&&p.Seconds>0&&p.Seconds<31536000&&!math.IsNaN(p.Grams)&&!math.IsNaN(p.Seconds)}
func makerLookup(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Maker")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
 var in struct{URL string `json:"url"`}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&in)!=nil{fail(w,errors.New("Link inválido"));return}
 u,e:=url.Parse(in.URL);if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Host!="makerworld.com"&&u.Host!="www.makerworld.com"){fail(w,errors.New("Use um link HTTPS de modelo MakerWorld."));return}
 m:=makerPath.FindStringSubmatch(u.Path);if len(m)!=2{fail(w,errors.New("Abra o modelo no MakerWorld e copie o link completo."));return}
 client:=&http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,_:=http.NewRequestWithContext(r.Context(),"GET","https://api.bambulab.com/v1/design-service/design/"+m[1],nil);req.Header.Set("Accept","application/json")
 resp,e:=client.Do(req);if e!=nil{fail(w,errors.New("MakerWorld indisponível. Importe o 3MF fatiado."));return};defer resp.Body.Close()
 if resp.StatusCode!=200{fail(w,errors.New("MakerWorld não liberou os dados públicos. Importe o 3MF fatiado."));return}
 var d map[string]any;if json.NewDecoder(io.LimitReader(resp.Body,8<<20)).Decode(&d)!=nil{fail(w,errors.New("Resposta incompatível. Importe o 3MF."));return}
 if x,ok:=d["data"].(map[string]any);ok{d=x}
 out:=makerResult{Title:makerText(d["title"]),License:makerText(d["license"]),Cover:makerText(d["coverUrl"]),Profiles:[]makerProfile{}}
 if out.Cover==""{out.Cover=makerText(d["cover"])}
 instances,_:=d["instances"].([]any)
 for _,v:=range instances{a,ok:=v.(map[string]any);if !ok{continue};id:=makerText(a["id"]);if id==""{if n:=makerNum(a["id"]);n>0{id=strconv.FormatFloat(n,'f',0,64)}};if id==""{id=makerText(a["profileId"]);if id==""{if n:=makerNum(a["profileId"]);n>0{id=strconv.FormatFloat(n,'f',0,64)}}};p:=makerProfile{ID:id,Title:makerText(a["title"]),Printer:makerText(a["printerModel"]),Grams:makerNum(a["weight"]),Seconds:makerNum(a["prediction"]),Plates:1};if p.Printer==""{p.Printer=makerText(a["printer"])};if p.Printer==""&&strings.Contains(strings.ToLower(p.Title),"a1 mini"){p.Printer="A1 mini"}
 if plates,ok:=a["plates"].([]any);ok&&len(plates)>0{p.Plates=len(plates);var g,t float64;complete:=true;for _,v:=range plates{z,ok:=v.(map[string]any);if !ok{complete=false;break};wg,ts:=makerNum(z["weight"]),makerNum(z["prediction"]);if wg<=0||ts<=0{complete=false;break};g+=wg;t+=ts};if complete{p.Grams=g;p.Seconds=t}}
 if makerValid(p){out.Profiles=append(out.Profiles,p)};if len(out.Profiles)>=100{break}}
 if out.Title==""{fail(w,errors.New("Modelo não identificado. Importe o 3MF."));return};reply(w,out)
}
type makerXML struct{Plates []struct{Meta []struct{Key string `xml:"key,attr"`; Value string `xml:"value,attr"`} `xml:"metadata"`; Filaments []struct{Used string `xml:"used_g,attr"`} `xml:"filament"`} `xml:"plate"`}
func maker3MF(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Maker")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
 const limit=100<<20
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,limit));if e!=nil{fail(w,errors.New("Arquivo excede 100 MB ou não pôde ser lido."));return}
 z,e:=zip.NewReader(bytes.NewReader(raw),int64(len(raw)));if e!=nil{fail(w,errors.New("3MF inválido."));return}
 for _,f:=range z.File{if !strings.EqualFold(f.Name,"Metadata/slice_info.config"){continue};if f.UncompressedSize64>4<<20{break};rc,e:=f.Open();if e!=nil{break};var x makerXML;e=xml.NewDecoder(io.LimitReader(rc,4<<20)).Decode(&x);rc.Close();if e!=nil{break};p:=makerProfile{Title:"Projeto 3MF fatiado",Plates:len(x.Plates)};complete:=len(x.Plates)>0
 for _,plate:=range x.Plates{var g,t float64;for _,m:=range plate.Meta{switch m.Key{case "prediction":t,_=strconv.ParseFloat(m.Value,64);case "weight":g,_=strconv.ParseFloat(m.Value,64);case "printer_model_id":p.Printer=m.Value}}
 if g<=0{for _,f:=range plate.Filaments{v,_:=strconv.ParseFloat(f.Used,64);g+=v}};if g<=0||t<=0{complete=false};p.Grams+=g;p.Seconds+=t}
 if complete&&makerValid(p){reply(w,makerResult{Profiles:[]makerProfile{p}});return}}
 fail(w,errors.New("O 3MF não contém peso e tempo completos. Fatie no Bambu Studio e exporte o projeto fatiado."))
}
