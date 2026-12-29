package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "embed"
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
 "runtime"
 webview2 "github.com/jchv/go-webview2"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "syscall"
 "time"
 "unsafe"
)

//go:embed index.html logo.svg printer-cloud.js
var assets embed.FS

var version = "8.70"
const origin = "http://127.0.0.1:43872"
const addr = "127.0.0.1:43872"
const feed = "https://raw.githubusercontent.com/Lawater13/Printei/main/update.json"
const releasePrefix = "https://github.com/Lawater13/Printei/releases/download/"
var verPattern = regexp.MustCompile("^[0-9]{1,6}\\.[0-9]{1,6}$")
var user32 = syscall.NewLazyDLL("user32.dll")
var messageBox = user32.NewProc("MessageBoxW")
var beep = user32.NewProc("MessageBeep")

func notice(s string, flags uintptr) uintptr {
 a,_:=syscall.UTF16PtrFromString(strings.ReplaceAll(s,"\x00",""))
 b,_:=syscall.UTF16PtrFromString("Printei Hub")
 n,_,_:=messageBox.Call(0,uintptr(unsafe.Pointer(a)),uintptr(unsafe.Pointer(b)),flags|0x40000)
 return n
}

type manifest struct { Version string `json:"version"`; URL string `json:"url"`; SHA string `json:"sha256"` }
func newer(a,b string) bool {
 if !verPattern.MatchString(a)||!verPattern.MatchString(b){return false}
 x,y:=strings.Split(a,"."),strings.Split(b,".")
 for i:=0;i<2;i++{p,_:=strconv.Atoi(x[i]);q,_:=strconv.Atoi(y[i]);if p!=q{return p>q}}
 return false
}
var client = &http.Client{Timeout:90*time.Second,CheckRedirect:func(r *http.Request,via []*http.Request)error{
 h:=r.URL.Hostname()
 if len(via)>5||r.URL.Scheme!="https"||r.URL.User!=nil||(h!="github.com"&&h!="raw.githubusercontent.com"&&!strings.HasSuffix(h,".githubusercontent.com")){return errors.New("Redirecionamento inválido")}
 return nil
}}
func get(u string,max int64)([]byte,error){
 req,e:=http.NewRequest("GET",u,nil);if e!=nil{return nil,e};req.Header.Set("Cache-Control","no-cache, no-store, max-age=0");req.Header.Set("Pragma","no-cache")
 r,e:=client.Do(req);if e!=nil{return nil,e};defer r.Body.Close()
 if r.StatusCode!=200{return nil,fmt.Errorf("HTTP %d",r.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(r.Body,max+1));if int64(len(b))>max{return nil,errors.New("Arquivo grande demais")};return b,e
}
func valid(m manifest) error {
 if !verPattern.MatchString(m.Version){return errors.New("Versão inválida")}
 expected:=releasePrefix+"v"+m.Version+"/Printei-V"+m.Version+"-Portable.exe"
 u,e:=url.Parse(m.URL)
 if e!=nil||m.URL!=expected||u.Scheme!="https"||u.User!=nil{return errors.New("Endereço de atualização inválido")}
 h,e:=hex.DecodeString(m.SHA);if e!=nil||len(h)!=32{return errors.New("SHA-256 inválido")};return nil
}
func check()(manifest,error){
 var m manifest
 b,e:=get(feed+"?t="+strconv.FormatInt(time.Now().UnixNano(),10),16384);if e!=nil{return m,e}
 if e=json.Unmarshal(b,&m);e!=nil{return m,e}
 if !verPattern.MatchString(m.Version){return m,errors.New("Versão inválida")}
 if newer(m.Version,version){e=valid(m)}
 return m,e
}
func verify(b []byte,m manifest) error{
 h:=sha256.Sum256(b);want,e:=hex.DecodeString(m.SHA)
 if e!=nil||len(b)<2||string(b[:2])!="MZ"||!bytes.Equal(h[:],want){return errors.New("Integridade do executável inválida")}
 return nil
}
const uiFeed = "https://raw.githubusercontent.com/Lawater13/Printei/main/ui-update.json"
type uiPackage struct { Version string `json:"version"`; Core string `json:"core"`; Commit string `json:"commit"`; SHA string `json:"sha256"`; HTML string `json:"html,omitempty"` }
var uiMu sync.RWMutex
var uiCurrent uiPackage
var uiDir string
var commitPattern=regexp.MustCompile("^[a-f0-9]{40}$")
func uiValid(p uiPackage)bool{
 h,e:=hex.DecodeString(p.SHA)
 return p.Core==version&&verPattern.MatchString(p.Version)&&newer(p.Version,version)&&commitPattern.MatchString(p.Commit)&&e==nil&&len(h)==32
}
func uiVerify(p uiPackage)bool{
 h:=sha256.Sum256([]byte(p.HTML))
 return uiValid(p)&&hex.EncodeToString(h[:])==p.SHA&&strings.HasPrefix(p.HTML,"<!doctype html>")&&strings.HasSuffix(strings.TrimSpace(p.HTML),"</html>")
}
func loadUI(){
 b,e:=os.ReadFile(filepath.Join(uiDir,"interface.json"));if e!=nil{return}
 var p uiPackage;if json.Unmarshal(b,&p)==nil&&uiVerify(p){uiCurrent=p}
}
func uiVersion()string{uiMu.RLock();defer uiMu.RUnlock();if uiCurrent.Version!=""{return uiCurrent.Version};return version}
func checkUI()(uiPackage,error){
 var p uiPackage
 b,e:=get(uiFeed+"?t="+strconv.FormatInt(time.Now().UnixNano(),10),16384);if e!=nil{return p,e}
 if e=json.Unmarshal(b,&p);e!=nil{return p,e}
 if verPattern.MatchString(p.Version)&&!newer(p.Version,uiVersion()){return uiPackage{},nil};if !uiValid(p){return uiPackage{},fmt.Errorf("Interface %s incompatível com o executável %s (requer %s), ou manifesto inválido",p.Version,version,p.Core)};return p,nil
}
func installUI(p uiPackage)error{
 if !uiValid(p)||!newer(p.Version,uiVersion()){return errors.New("Interface incompatível")}
 b,e:=get("https://raw.githubusercontent.com/Lawater13/Printei/"+p.Commit+"/app/index.html",4<<20);if e!=nil{return e}
 p.HTML=string(b);if !uiVerify(p){return errors.New("Integridade da interface inválida")}
 if e=os.MkdirAll(uiDir,0700);e!=nil{return e}
 data,e:=json.Marshal(p);if e!=nil{return e}
 uiMu.Lock();defer uiMu.Unlock()
 target:=filepath.Join(uiDir,"interface.json")
 if old,e:=os.ReadFile(target);e==nil{if e=os.WriteFile(target+".bak",old,0600);e!=nil{return e}}
 f,e:=os.CreateTemp(uiDir,"interface-*.tmp");if e!=nil{return e};defer os.Remove(f.Name())
 _,e=f.Write(data);closeErr:=f.Close();if e!=nil{return e};if closeErr!=nil{return closeErr}
 if e=os.Rename(f.Name(),target);e!=nil{return e};uiCurrent=p;return nil
}
var updating atomic.Bool
func install(m manifest) error {
 if e:=valid(m);e!=nil{return e}
 if !newer(m.Version,version){return errors.New("Nenhuma atualização nova")}
 b,e:=get(m.URL,100<<20);if e!=nil{return e};if e=verify(b,m);e!=nil{return e}
 self,e:=os.Executable();if e!=nil{return e}
 stage,e:=os.MkdirTemp(filepath.Dir(self),".printei-update-");if e!=nil{return e}
 success:=false;defer func(){if !success{os.RemoveAll(stage)}}()
 next:=filepath.Join(stage,"next.exe");helper:=filepath.Join(stage,"helper.exe")
 if e=os.WriteFile(next,b,0600);e!=nil{return e}
 old,e:=os.ReadFile(self);if e!=nil{return e};if e=os.WriteFile(helper,old,0600);e!=nil{return e}
 if e=exec.Command(helper,"--apply-update",self,m.Version,m.SHA,strconv.Itoa(os.Getpid())).Start();e!=nil{return e};success=true
 return nil
}
func applyUpdate(target,newVersion,sha,parentPID string)error{
 self,e:=os.Executable();if e!=nil{return e}
 stage:=filepath.Dir(self)
 if filepath.Dir(stage)!=filepath.Dir(target)||!strings.HasPrefix(filepath.Base(stage),".printei-update-")||!verPattern.MatchString(newVersion){return errors.New("Pasta de atualização inválida")}
 pid,e:=strconv.ParseUint(parentPID,10,32);if e!=nil{return e};h,e:=syscall.OpenProcess(0x00100000,false,uint32(pid));if e==nil{defer syscall.CloseHandle(h);status,e:=syscall.WaitForSingleObject(h,30000);if e!=nil||status!=0{return errors.New("A versão anterior não encerrou")}}else if e!=syscall.Errno(87){return e}
 next:=filepath.Join(stage,"next.exe");b,e:=os.ReadFile(next);if e!=nil{return e}
 if e=verify(b,manifest{SHA:sha});e!=nil{return e}
 bak:=target+".bak";_ = os.Remove(bak)
 deadline:=time.Now().Add(30*time.Second)
 for {e=os.Rename(target,bak);if e==nil{break};if time.Now().After(deadline){return e};time.Sleep(350*time.Millisecond)}
 if e=os.Rename(next,target);e!=nil{_ = os.Rename(bak,target);_ = exec.Command(target).Start();return e}
 if e=exec.Command(target).Start();e!=nil{_ = os.Remove(target);_ = os.Rename(bak,target);_ = exec.Command(target).Start();return e}
 if strings.EqualFold(filepath.Base(target),"Printei-app.exe")&&strings.EqualFold(filepath.Base(filepath.Dir(target)),"PrinteiLauncher"){_ = os.WriteFile(filepath.Join(filepath.Dir(target),"version.txt"),[]byte(newVersion),0600)}
 return nil
}

type job struct { ID string `json:"id"`; Name string `json:"name"`; Deadline string `json:"deadline"` }
var alarms struct{sync.Mutex;jobs []job;ack map[string]bool;open string;active bool}
var manaus=time.FixedZone("Manaus",-4*3600)
func key(j job)string{return j.ID+"|"+j.Deadline}
func fire(j job){
 defer func(){alarms.Lock();alarms.active=false;alarms.ack[key(j)]=true;alarms.Unlock()}()
 beep.Call(0x30)
 if notice("Prazo de entrega: "+j.Name+"\n"+j.Deadline+"\n\nAbrir pedido?",4|32)==6{alarms.Lock();alarms.open=j.ID;alarms.Unlock()}
}
func scan(){
 alarms.Lock();defer alarms.Unlock()
 if alarms.active{return}
 for _,j:=range alarms.jobs {
  t,e:=time.ParseInLocation("2006-01-02T15:04",j.Deadline,manaus)
  if e==nil&&!alarms.ack[key(j)]&&!t.After(time.Now()){alarms.active=true;go fire(j);return}
 }
}
func authorized(r *http.Request,header string)bool{
 return r.Method=="POST"&&r.Host==addr&&r.Header.Get(header)=="1"&&(r.Header.Get("Origin")==""||r.Header.Get("Origin")==origin)
}
func reply(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");_ = json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,e error){w.WriteHeader(400);reply(w,map[string]string{"error":e.Error()})}
var lastSeen atomic.Int64
var pageLifecycle sync.Mutex
var pageGeneration uint64
var activePage string

const buttonScript = `<script>(function(){
const buttons=[];const mainButton=document.getElementById('updateCheck');if(mainButton)buttons.push(mainButton);
const gate=document.getElementById('cloudGate');if(gate){const card=gate.querySelector('.cg-card');if(card){const b=document.createElement('button');b.type='button';b.id='loginUpdateCheck';b.textContent='↻ Atualizar Printei Hub';b.style.cssText='width:100%;margin-top:14px;background:#332544;border:1px solid #a855f7;color:#e9d5ff;border-radius:9px;padding:12px';const note=card.querySelector('.cg-note');if(note)card.insertBefore(b,note);else card.append(b);buttons.push(b)}}
let busy=false;
async function request(path){const r=await fetch(path,{method:'POST',headers:{'X-Printei-Update':'1'},cache:'no-store'});const raw=await r.text();let d;try{d=JSON.parse(raw)}catch{throw Error("Resposta inválida do atualizador (HTTP "+r.status+")")}if(!r.ok||d.error)throw Error(d.error||("Falha na atualização (HTTP "+r.status+")"));return d}
function state(label,disabled){for(const b of buttons){b.disabled=disabled;b.textContent=label|| (b===mainButton?'↻ Atualizar':'↻ Atualizar Printei Hub')}}
function updateDialog(title,message,question=false){return new Promise(resolve=>{const d=document.createElement('dialog');d.style.cssText='width:min(440px,90vw);box-sizing:border-box;background:#211d2b;color:#f7f0ff;border:1px solid #a855f7;border-radius:18px;padding:26px;box-shadow:0 20px 70px #0009;font:15px system-ui';const icon=document.createElement('div');icon.textContent='↻';icon.style.cssText='display:grid;place-items:center;width:46px;height:46px;border-radius:13px;background:#9333ea33;color:#c084fc;font-size:28px;margin-bottom:16px';const h=document.createElement('h2');h.textContent=title;h.style.cssText='margin:0 0 12px;font-size:22px';const p=document.createElement('p');p.textContent=message;p.style.cssText='margin:0 0 22px;color:#d4c6e5;line-height:1.6';const row=document.createElement('div');row.style.cssText='display:flex;justify-content:flex-end;gap:10px';function button(label,primary,value){const b=document.createElement('button');b.type='button';b.textContent=label;b.style.cssText='padding:11px 18px;border-radius:9px;border:1px solid #a855f755;color:white;background:'+(primary?'#9333ea':'#393043')+';font-weight:700;cursor:pointer';b.onclick=()=>d.close(value?'ok':'cancel');row.append(b)}if(question)button('Agora não',false,false);button(question?'Atualizar agora':'OK',true,true);d.append(icon,h,p,row);document.body.append(d);d.addEventListener('close',()=>{const ok=d.returnValue==='ok';d.remove();resolve(ok)},{once:true});d.showModal()})}
async function update(){if(busy)return;busy=true;state('Verificando…',true);try{const m=await request('/update/check');if(!m.available){await updateDialog('Printei Hub atualizado','Você já está na versão '+m.current+'.');return}const message='Printei Hub '+m.version+' disponível. Deseja atualizar agora?';if(!await updateDialog('Nova atualização disponível',message,true))return;state('Baixando…',true);const result=await request('/update/install');if(result.light){window.location.reload();return}state('Reiniciando…',true);try{window.close()}catch{}}catch(e){await updateDialog('Não foi possível atualizar',e.message)}finally{busy=false;state('',false)}}
for(const b of buttons)b.onclick=update;
setTimeout(async()=>{try{const m=await request('/update/check');if(m.available&&!busy)state('↻ Atualizar • '+m.version,false)}catch{}},3000);
const pageID=crypto.randomUUID();
function lifecycle(action){return fetch('/lifecycle/'+action,{method:'POST',headers:{'X-Printei-Lifecycle':'1','Content-Type':'text/plain'},body:pageID,keepalive:true,cache:'no-store'}).catch(()=>{})}
lifecycle('open');
window.addEventListener('pageshow',()=>lifecycle('open'));
window.addEventListener('pagehide',()=>lifecycle('close'));
setInterval(()=>fetch('/status',{cache:'no-store'}).catch(()=>{}),20000);
})();</script>`
var printerCloudAPI = newPrinterCloud(printerCloudURL, origin)


// Each editing session uses an isolated working directory; IndexedDB remains the original.
var projectSessions = struct{sync.Mutex; paths map[string]string}{paths:make(map[string]string)}
func bambuStudioPath() string {
 for _,root:=range []string{os.Getenv("ProgramW6432"),os.Getenv("ProgramFiles"),os.Getenv("ProgramFiles(x86)"),filepath.Join(os.Getenv("LOCALAPPDATA"),"Programs")} {
  if root=="" {continue}
  for _,dir:=range []string{"Bambu Studio","BambuStudio"} {
   p:=filepath.Join(root,dir,"bambu-studio.exe"); if st,e:=os.Stat(p);e==nil&&!st.IsDir(){return p}
  }
 }
 return ""
}
func projectExtension(name string) string {
 ext:=strings.ToLower(filepath.Ext(name));switch ext{case ".stl",".3mf",".gcode",".obj":return ext};return ""
}
func projectBridge(w http.ResponseWriter,r *http.Request){
 if !authorized(r,"X-Printei-Project")||r.Header.Get("Origin")!=origin {http.Error(w,"Acesso negado",403);return}
 switch r.URL.Path{
 case "/project/open":
  ext:=projectExtension(r.URL.Query().Get("name"));if ext==""{fail(w,errors.New("Formato não suportado"));return}
  studio:=bambuStudioPath();if studio==""{fail(w,errors.New("Bambu Studio não localizado na instalação padrão do Windows"));return}
  root:=filepath.Join(os.Getenv("LOCALAPPDATA"),"Printei-WebView2-Test","ProjectWork");if e:=os.MkdirAll(root,0700);e!=nil{fail(w,e);return}
  dir,e:=os.MkdirTemp(root,"edit-");if e!=nil{fail(w,e);return}
  path:=filepath.Join(dir,"projeto"+ext);f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{os.RemoveAll(dir);fail(w,e);return}
  n,e:=io.Copy(f,http.MaxBytesReader(w,r.Body,512<<20));ce:=f.Close();if e!=nil||ce!=nil||n==0{os.RemoveAll(dir);fail(w,errors.New("Arquivo vazio, inválido ou maior que 512 MB"));return}
  cmd:=exec.Command(studio,path);if e=cmd.Start();e!=nil{os.RemoveAll(dir);fail(w,e);return};go cmd.Wait()
  token:=filepath.Base(dir);projectSessions.Lock();projectSessions.paths[token]=dir;projectSessions.Unlock()
  reply(w,map[string]string{"token":token,"path":path,"savePath":filepath.Join(dir,"projeto.3mf")})
 case "/project/reopen":
  token:=r.URL.Query().Get("token");projectSessions.Lock();dir:=projectSessions.paths[token];projectSessions.Unlock()
  if dir==""{w.WriteHeader(http.StatusGone);return}
  studio:=bambuStudioPath();if studio==""{fail(w,errors.New("Bambu Studio não localizado"));return}
  var path string
  for _,ext:=range []string{".3mf",".stl",".obj",".gcode"}{p:=filepath.Join(dir,"projeto"+ext);if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular(){path=p;break}}
  if path==""{fail(w,errors.New("Arquivo da sessão não encontrado"));return}
  cmd:=exec.Command(studio,path);if e:=cmd.Start();e!=nil{fail(w,e);return};go cmd.Wait()
  reply(w,map[string]string{"token":token,"path":path,"savePath":filepath.Join(dir,"projeto.3mf")})
 case "/project/read":
  token:=r.URL.Query().Get("token");projectSessions.Lock();dir:=projectSessions.paths[token];projectSessions.Unlock()
  if dir==""{fail(w,errors.New("Sessão encerrada. Abra o projeto novamente ou importe o 3MF manualmente."));return}
  f,e:=os.Open(filepath.Join(dir,"projeto.3mf"));if e!=nil{fail(w,errors.New("Salve o projeto como projeto.3mf na pasta de edição indicada."));return};defer f.Close()
  st,e:=f.Stat();if e!=nil||!st.Mode().IsRegular()||st.Size()<4||st.Size()>512<<20{fail(w,errors.New("Arquivo inválido ou maior que 512 MB"));return}
  var sig [4]byte;if _,e=io.ReadFull(f,sig[:]);e!=nil||string(sig[:])!="PK\x03\x04"{fail(w,errors.New("O arquivo não é um projeto 3MF válido"));return};if _,e=f.Seek(0,0);e!=nil{fail(w,e);return}
  w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Length",strconv.FormatInt(st.Size(),10));_,_=io.Copy(w,f)
 default:http.NotFound(w,r)
 }
}

func whatsappRunning() bool {
 root:=os.Getenv("SystemRoot");if root==""{return false}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,filepath.Join(root,"System32","tasklist.exe"),"/FO","CSV","/NH")
 cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
 out,e:=cmd.Output();if e!=nil{return false}
 for _,line:=range strings.Split(string(out),"\n"){line=strings.ToLower(strings.TrimSpace(line));if strings.HasPrefix(line,`"whatsapp.exe",`)||strings.HasPrefix(line,`"whatsapp.root.exe",`){return true}}
 return false
}

func serve(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/makerworld/lookup"{makerLookup(w,r);return};if r.URL.Path=="/makerworld/3mf"{maker3MF(w,r);return}
 if r.URL.Path=="/makerworld/auth"{makerAuth(w,r);return};if r.URL.Path=="/makerworld/geometry"{makerGeometry(w,r);return}
 if r.Host!=addr{http.Error(w,"Host inválido",403);return}
 w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","no-store")
 lastSeen.Store(time.Now().Unix())
 if strings.HasPrefix(r.URL.Path,"/drive/"){driveBridge(w,r);return}
 if strings.HasPrefix(r.URL.Path,"/project/"){projectBridge(w,r);return}
 if strings.HasPrefix(r.URL.Path,"/printer-cloud/"){printerCloudAPI.serve(w,r);return}
 switch r.URL.Path{
 case "/receipt/file":
  if !authorized(r,"X-Printei-Receipt")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
  var req struct{Name string `json:"name"`; PDF []byte `json:"pdf"`; Action string `json:"action"`}
  if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,48<<20)).Decode(&req);e!=nil||len(req.PDF)<5||len(req.PDF)>32<<20||string(req.PDF[:5])!="%PDF-"||(req.Action!="prepare"&&req.Action!="save"&&req.Action!="open"&&req.Action!="folder"){http.Error(w,"PDF inválido",400);return}
  if req.Name==""||len([]rune(req.Name))>220||strings.ContainsAny(req.Name,"<>:\"/\\|?*")||strings.ContainsFunc(req.Name,func(c rune)bool{return c<32})||filepath.Base(req.Name)!=req.Name||!strings.HasSuffix(strings.ToLower(req.Name),".pdf"){http.Error(w,"Nome inválido",400);return}
  root:=filepath.Join(filepath.Dir(uiDir),"Recibos")
  if req.Action!="save"{root=filepath.Join(root,"Temporarios");sum:=sha256.Sum256(req.PDF);root=filepath.Join(root,hex.EncodeToString(sum[:]))}
  if e:=os.MkdirAll(root,0700);e!=nil{fail(w,e);return}
  target:=filepath.Join(root,req.Name)
  old,e:=os.ReadFile(target)
  if e!=nil||!bytes.Equal(old,req.PDF){f,e:=os.CreateTemp(root,"recibo-*.tmp");if e!=nil{fail(w,e);return};defer os.Remove(f.Name());_,e=f.Write(req.PDF);ce:=f.Close();if e==nil{e=ce};if e==nil{e=os.Rename(f.Name(),target)};if e!=nil{fail(w,e);return}}
  if req.Action=="open"||req.Action=="folder"{dest:=target;if req.Action=="folder"{dest=root};p,e:=syscall.UTF16PtrFromString(dest);if e!=nil{fail(w,e);return};verb,_:=syscall.UTF16PtrFromString("open");n,_,_:=syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,uintptr(unsafe.Pointer(verb)),uintptr(unsafe.Pointer(p)),0,0,1);if n<=32{fail(w,errors.New("Não foi possível abrir o arquivo"));return}}
  reply(w,map[string]any{"ok":true,"path":target});return
 case "/makerworld/explore":
  if !authorized(r,"X-Printei-Maker")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
  var req struct{Query string `json:"query"`}
  if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,4096)).Decode(&req);e!=nil||len(req.Query)>500{http.Error(w,"Pesquisa inválida",400);return}
  exe,e:=os.Executable();if e!=nil{fail(w,e);return};cmd:=exec.Command(exe,"--maker-explore",req.Query);if e=cmd.Start();e!=nil{fail(w,e);return};go cmd.Wait();reply(w,map[string]bool{"ok":true});return
 case "/whatsapp/open":
  if !authorized(r,"X-Printei-WhatsApp"){http.Error(w,"Acesso negado",403);return}
  var req struct{Phone string `json:"phone"`; Text string `json:"text"`; WebOnly bool `json:"webOnly"`}
  if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,32768)).Decode(&req);e!=nil||len(req.Text)>12000||(req.Phone!=""&&!regexp.MustCompile("^[0-9]{10,15}$").MatchString(req.Phone)){http.Error(w,"Dados inválidos",400);return}
  q:=url.Values{};if req.Phone!=""{q.Set("phone",req.Phone)};q.Set("text",req.Text)
  openURL:=func(raw string)bool{target,e:=syscall.UTF16PtrFromString(raw);if e!=nil{return false};verb,_:=syscall.UTF16PtrFromString("open");n,_,_:=syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,uintptr(unsafe.Pointer(verb)),uintptr(unsafe.Pointer(target)),0,0,1);return n>32}
  if !req.WebOnly && req.Phone!="" && whatsappRunning() && openURL("whatsapp://send?"+q.Encode()){reply(w,map[string]any{"ok":true,"target":"desktop"});return}
  u:=url.URL{Scheme:"https",Host:"web.whatsapp.com",Path:"/send",RawQuery:q.Encode()}
  if !openURL(u.String()){fail(w,errors.New("Não foi possível abrir o navegador"));return};reply(w,map[string]any{"ok":true,"target":"browser"});return
 case "/status":reply(w,map[string]string{"version":version,"app":"Printei"});return
 case "/lifecycle/open","/lifecycle/close":
  if !authorized(r,"X-Printei-Lifecycle")||r.Header.Get("Origin")!=origin{http.Error(w,"Acesso negado",403);return}
  b,e:=io.ReadAll(io.LimitReader(r.Body,65));if e!=nil||len(b)!=36{http.Error(w,"Sessão inválida",400);return}
  id:=string(b)
  pageLifecycle.Lock()
  if r.URL.Path=="/lifecycle/open"{activePage=id;pageGeneration++}else if activePage==id{
   pageGeneration++;generation:=pageGeneration
   go func(){time.Sleep(2*time.Second);pageLifecycle.Lock();defer pageLifecycle.Unlock();if pageGeneration==generation&&activePage==id&&!updating.Load(){os.Exit(0)}}()
  }
  pageLifecycle.Unlock()
  w.WriteHeader(http.StatusNoContent);return
 case "/alarm":
  if !authorized(r,"X-Printei-Alarm"){http.Error(w,"Acesso negado",403);return}
  b,e:=io.ReadAll(io.LimitReader(r.Body,4097));if e!=nil||len(b)>4096{http.Error(w,"Mensagem inválida",400);return}
  go func(){beep.Call(0x30);notice(string(b),64)}();reply(w,map[string]bool{"ok":true});return
 case "/alarm-sync":
  if !authorized(r,"X-Printei-Alarm"){http.Error(w,"Acesso negado",403);return}
  var jobs []job;if e:=json.NewDecoder(http.MaxBytesReader(w,r.Body,2<<20)).Decode(&jobs);e!=nil||len(jobs)>5000{http.Error(w,"Dados inválidos",400);return}
  alarms.Lock();alarms.jobs=jobs;ack:=make([]string,0,len(alarms.ack));for k:=range alarms.ack{ack=append(ack,k)};opened:=alarms.open;alarms.open="";alarms.Unlock()
  reply(w,map[string]any{"ack":ack,"open":opened});scan();return
 case "/update/check","/update/install":
  if !authorized(r,"X-Printei-Update"){http.Error(w,"Acesso negado",403);return}
  if r.URL.Path=="/update/install"&&!updating.CompareAndSwap(false,true){fail(w,errors.New("Atualização em andamento"));return}
  m,e:=check()
  // A newer executable takes priority over the optional interface package.
  // The old check path accidentally reported available:false even when check() found it.
  if e==nil&&newer(m.Version,version)&&r.URL.Path=="/update/check"{
   reply(w,map[string]any{"current":uiVersion(),"version":m.Version,"core":version,"available":true,"light":false});return
  }
  if e!=nil||!newer(m.Version,version){
   p,ue:=checkUI()
   if ue!=nil{if e!=nil{e=fmt.Errorf("Executável: %v; interface: %v",e,ue)}else{e=ue}}else if newer(p.Version,uiVersion()){
    if r.URL.Path=="/update/check"{reply(w,map[string]any{"current":uiVersion(),"version":p.Version,"available":true,"light":true});return}
    e=installUI(p);updating.Store(false);if e!=nil{fail(w,e);return};reply(w,map[string]bool{"ok":true,"light":true});return
   }
  }
  if r.URL.Path=="/update/check"{if e!=nil{fail(w,e);return};reply(w,map[string]any{"current":uiVersion(),"version":uiVersion(),"core":version,"available":false});return}
  if e==nil{e=install(m)}
  if e!=nil{updating.Store(false);fail(w,e);return}
  reply(w,map[string]bool{"ok":true});if f,ok:=w.(http.Flusher);ok{f.Flush()};go func(){time.Sleep(2*time.Second);os.Exit(0)}();return
 case "/","/index.html":
  pageLifecycle.Lock();pageGeneration++;activePage="";pageLifecycle.Unlock()
  b,_:=assets.ReadFile("index.html");uiMu.RLock();if uiCurrent.HTML!=""{b=[]byte(uiCurrent.HTML)};uiMu.RUnlock();html:=strings.ReplaceAll(string(b),"Printei v6.2 Portable","Printei Hub v"+uiVersion()+" Portable");html=strings.Replace(html,"</html>",buttonScript+"</html>",1);w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=io.WriteString(w,html);return
 case "/printer-cloud.js":
  b,_:=assets.ReadFile("printer-cloud.js");w.Header().Set("Content-Type","text/javascript; charset=utf-8");_,_=w.Write(b);return
 case "/logo.svg","/icon-512.png","/icon-192.png","/favicon.ico":
  b,_:=assets.ReadFile("logo.svg");w.Header().Set("Content-Type","image/svg+xml");_,_=w.Write(b);return
 case "/manifest.webmanifest":
  w.Header().Set("Content-Type","application/manifest+json");_,_=io.WriteString(w,`{"name":"Printei Hub","short_name":"Printei Hub","start_url":"/","display":"standalone","icons":[{"src":"/logo.svg","sizes":"any","type":"image/svg+xml"}]}`);return
 default:http.NotFound(w,r)
 }
}
func edgePath()string{
 for _,root:=range []string{os.Getenv("ProgramFiles(x86)"),os.Getenv("ProgramFiles"),os.Getenv("LOCALAPPDATA"),os.Getenv("ProgramW6432")}{if root==""{continue};p:=filepath.Join(root,"Microsoft","Edge","Application","msedge.exe");if _,e:=os.Stat(p);e==nil{return p}}
 return ""
}
func main(){
 if len(os.Args)==6&&os.Args[1]=="--apply-update"{if e:=applyUpdate(os.Args[2],os.Args[3],os.Args[4],os.Args[5]);e!=nil{notice("Atualização não instalada: "+e.Error(),16)};return}
 if len(os.Args)==2&&os.Args[1]=="--version"{fmt.Println(version);return}
 root:=os.Getenv("LOCALAPPDATA");if root==""{notice("LOCALAPPDATA indisponível.",16);return}
 if len(os.Args)==4&&os.Args[1]=="--maker-pane"{runMakerPane(root,os.Args[2],os.Args[3]);return}
 if len(os.Args)==3&&os.Args[1]=="--maker-explore"{showMakerExplore(root,os.Args[2]);return}
 if len(os.Args)==3&&os.Args[1]=="--printer-auth"{showPrinterAuthorization(root,os.Args[2]);return}
 uiDir=filepath.Join(root,"Printei-WebView2-Test","Interface");loadUI()
 profile:=filepath.Join(root,"Printei-WebView2-Test","Perfil")
 if e:=os.MkdirAll(profile,0700);e!=nil{notice(e.Error(),16);return}
 authorizationFile:=filepath.Join(filepath.Dir(profile),"printer-access.dat")
 printerCloudAPI.credentials=loadPrinterAuthorization(authorizationFile)
 printerCloudAPI.launch=launchPrinterAuthorization
 printerCloudAPI.save=func(c printerCredentials)error{return savePrinterAuthorization(authorizationFile,c)}
 l,e:=net.Listen("tcp",addr);if e!=nil{notice("Feche a outra versão do Printei antes de abrir esta.",48);return}
 alarms.ack=make(map[string]bool)
 lastSeen.Store(time.Now().Unix())
 srv:=&http.Server{Handler:http.HandlerFunc(serve),ReadHeaderTimeout:5*time.Second}
 go srv.Serve(l)
 go func(){for range time.NewTicker(time.Second).C{scan()}}()
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 shell32:=syscall.NewLazyDLL("shell32.dll")
 appID,_:=syscall.UTF16PtrFromString("Printei.WebView2")
 shell32.NewProc("SetCurrentProcessExplicitAppUserModelID").Call(uintptr(unsafe.Pointer(appID)))
 title:="Printei Hub V"+version
 unhook:=maximizeAtCreation(title)
 w:=webview2.NewWithOptions(webview2.WebViewOptions{AutoFocus:true,DataPath:profile,WindowOptions:webview2.WindowOptions{Title:title,Width:1280,Height:800,Center:true,IconId:1}})
 unhook()
 if w==nil{notice("WebView2 indisponível. Instale o runtime Microsoft Edge WebView2 ou use a versão de backup.",16);return}
 defer w.Destroy()
 user32.NewProc("ShowWindow").Call(uintptr(w.Window()),3)
 installMakerPane(w,root)
 w.Navigate(origin+"/")
 w.Run()
}

func showMakerExplore(root,query string){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 profile:=filepath.Join(root,"Printei-WebView2-Test","MakerWorld")
 if e:=os.MkdirAll(profile,0700);e!=nil{notice(e.Error(),16);return}
 u:=url.URL{Scheme:"https",Host:"makerworld.com",Path:"/pt/search/models"};q:=url.Values{};q.Set("keyword",query);u.RawQuery=q.Encode()
 w:=webview2.NewWithOptions(webview2.WebViewOptions{AutoFocus:true,DataPath:profile,WindowOptions:webview2.WindowOptions{Title:"Printei Hub | Explorar MakerWorld",Width:1180,Height:820,Center:true,IconId:1}})
 if w==nil{notice("Não foi possível abrir o MakerWorld. Use seu navegador.",16);return};defer w.Destroy();w.Navigate(u.String());w.Run()
}


// Set the initial maximized style before WebView2 first shows its top-level window.
// A thread-local CBT hook avoids changing other applications or child browser windows.
func maximizeAtCreation(title string)func(){
 type startupRect struct{Left,Top,Right,Bottom int32}
 type startupCreate struct{
  Params,Instance,Menu,Parent uintptr
  CY,CX,Y,X int32
  Style int32
  Name,Class uintptr
  ExStyle uint32
 }
 type startupCBT struct{Create *startupCreate; InsertAfter uintptr}
 target,_:=syscall.UTF16FromString(title)
 next:=user32.NewProc("CallNextHookEx")
 var hook uintptr
 cb:=syscall.NewCallback(func(code int32,wp,lp uintptr)uintptr{
  if code==3&&lp!=0{
   info:=(*startupCBT)(unsafe.Pointer(lp));c:=info.Create
   if c!=nil&&c.Parent==0&&c.Name>65535&&c.Style&0x40000000==0{
    match:=true
    for i,v:=range target{if *(*uint16)(unsafe.Pointer(c.Name+uintptr(i)*2))!=v{match=false;break}}
    if match{
     c.Style|=0x01000000
     var work startupRect
     if ok,_,_:=user32.NewProc("SystemParametersInfoW").Call(0x0030,0,uintptr(unsafe.Pointer(&work)),0);ok!=0&&work.Right>work.Left&&work.Bottom>work.Top{
      c.X=work.Left;c.Y=work.Top;c.CX=work.Right-work.Left;c.CY=work.Bottom-work.Top
     }
    }
   }
  }
  result,_,_:=next.Call(hook,uintptr(code),wp,lp);return result
 })
 thread,_,_:=syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId").Call()
 hook,_,_=user32.NewProc("SetWindowsHookExW").Call(5,cb,0,thread)
 return func(){if hook!=0{user32.NewProc("UnhookWindowsHookEx").Call(hook)}}
}
