package main

import (
 "encoding/json"
 "encoding/base64"
 "io"
 "net/http"
 "errors"
 "net/url"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
 "unsafe"
 "github.com/jchv/go-webview2"
 "github.com/jchv/go-webview2/pkg/edge"
)

type makerPaneState struct {
 Show bool
 X,Y,Width,Height int
 Sequence uint64
 Action,Query string
}
type makerPaneStatus struct { Ready bool; Error,URL,Photo string; PhotoSequence uint64; Loaded bool }
func makerWrite(path string,v any)error{
 b,e:=json.Marshal(v);if e!=nil{return e}
 return os.WriteFile(path,b,0600)
}
func makerRead(path string,v any)bool{
 b,e:=os.ReadFile(path);return e==nil&&json.Unmarshal(b,v)==nil
}
func installMakerPane(w webview2.WebView,root string){
 var mu sync.Mutex
 var dir string
 var state makerPaneState
 var running,ready bool
 var generation uint64
 notify:=func(js string){w.Dispatch(func(){w.Eval(js)})}
 launch:=func()error{
  if running{return nil}
  base:=filepath.Join(root,"Printei-WebView2-Test")
  if e:=os.MkdirAll(base,0700);e!=nil{return e}
  d,e:=os.MkdirTemp(base,"maker-pane-");if e!=nil{return e}
  exe,e:=os.Executable();if e!=nil{os.RemoveAll(d);return e}
  if e=makerWrite(filepath.Join(d,"command.json"),state);e!=nil{os.RemoveAll(d);return e}
  cmd:=exec.Command(exe,"--maker-pane",strconv.FormatUint(uint64(uintptr(w.Window())),10),d)
  if e=cmd.Start();e!=nil{os.RemoveAll(d);return e}
  dir=d;running=true;ready=false;generation++;g:=generation
  exited:=make(chan error,1);go func(){exited<-cmd.Wait()}()
  go func(){
   defer os.RemoveAll(d)
   timer:=time.NewTicker(200*time.Millisecond);defer timer.Stop()
   start:=time.Now();var last makerPaneStatus
   for {
    select{
    case <-exited:
     mu.Lock();if generation==g{running=false;ready=false};mu.Unlock()
     notify("window.printeiMakerInitFailed?.('Navegador encerrado. Clique em pesquisar para tentar novamente.')");return
    case <-timer.C:
     var status makerPaneStatus
     if makerRead(filepath.Join(d,"status.json"),&status)&&status!=last{
      if status.Ready&&!last.Ready{mu.Lock();ready=true;mu.Unlock();notify("window.printeiMakerInitialized?.()")}
      if status.Error!=""&&status.Error!=last.Error{b,_:=json.Marshal(status.Error);notify("window.printeiMakerInitFailed?.("+string(b)+")")}
      if status.URL!=last.URL&&status.URL!=""{b,_:=json.Marshal(status.URL);notify("window.printeiMakerCurrent?.("+string(b)+")")}
      if status.PhotoSequence!=last.PhotoSequence&&status.Photo!=""{b,_:=json.Marshal(status.Photo);notify("window.printeiMakerPhoto?.("+string(b)+")")}
      if status.Loaded&&!last.Loaded{notify("window.printeiMakerLoaded?.(true)")}
      last=status
     }
     if !last.Ready&&time.Since(start)>25*time.Second{_ = cmd.Process.Kill();continue}
    }
   }
  }()
  return nil
 }
 _=w.Bind("makerPaneLayout",func(show bool,x,y,width,height int)error{
  mu.Lock();defer mu.Unlock()
  if show&&(x<0||y<0||width<50||height<50||width>20000||height>20000){return errors.New("Área inválida")}
  state.Show=show;state.X=x;state.Y=y;state.Width=width;state.Height=height
  if !running{if !show{return nil};return launch()}
  return makerWrite(filepath.Join(dir,"command.json"),state)
 })
 _=w.Bind("makerPanePhoto",func(raw string)(string,error){
  u,e:=url.Parse(raw);if e!=nil||!makerPhotoURL(u){return "",errors.New("Imagem fora dos servidores autorizados")}
  client:=&http.Client{Timeout:20*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{if len(via)>3||!makerPhotoURL(req.URL){return errors.New("Redirecionamento inválido")};return nil}}
  req,e:=http.NewRequest("GET",u.String(),nil);if e!=nil{return "",e};req.Header.Set("Referer","https://makerworld.com/");req.Header.Set("User-Agent","Mozilla/5.0")
  resp,e:=client.Do(req);if e!=nil{return "",e};defer resp.Body.Close()
  if resp.StatusCode!=200{return "",errors.New("Servidor de imagens indisponível")}
  b,e:=io.ReadAll(io.LimitReader(resp.Body,(12<<20)+1));if e!=nil||len(b)>12<<20{return "",errors.New("Imagem muito grande")}
  mime:=http.DetectContentType(b);switch mime{case "image/jpeg","image/png","image/webp","image/gif":default:return "",errors.New("Formato de imagem não suportado")}
  return "data:"+mime+";base64,"+base64.StdEncoding.EncodeToString(b),nil
 })
 _=w.Bind("makerPaneAction",func(action,query string)error{
  mu.Lock();defer mu.Unlock()
  if !running||!ready{return errors.New("Navegador ainda não iniciado")}
  switch action{case "search","back","forward","reload","photo":default:return errors.New("Ação inválida")}
  if len(query)>500{return errors.New("Pesquisa longa demais")}
  state.Sequence++;state.Action=action;state.Query=query
  return makerWrite(filepath.Join(dir,"command.json"),state)
 })
}

type makerMsg struct { Hwnd uintptr; Message uint32; WParam,LParam uintptr; Time uint32; X,Y int32; Private uint32 }
func runMakerPane(root,parentArg,dir string){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 id,e:=strconv.ParseUint(parentArg,10,64);if e!=nil{return};parent:=uintptr(id)
 base:=filepath.Join(root,"Printei-WebView2-Test")
 if filepath.Dir(filepath.Clean(dir))!=base||!strings.HasPrefix(filepath.Base(dir),"maker-pane-"){return}
 statusPath:=filepath.Join(dir,"status.json");status:=makerPaneStatus{}
 report:=func(){_ = makerWrite(statusPath,status)}
 failPane:=func(msg string){status.Error=msg;report();time.Sleep(400*time.Millisecond)}
 isWindow:=user32.NewProc("IsWindow")
 if n,_,_:=isWindow.Call(parent);n==0{return}
 class,_:=syscall.UTF16PtrFromString("STATIC")
 title,_:=syscall.UTF16PtrFromString("")
 host,_,_:=user32.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(class)),uintptr(unsafe.Pointer(title)),0x46000000,0,0,1,1,parent,0,0,0)
 if host==0{failPane("Não foi possível criar painel nativo.");return}
 defer user32.NewProc("DestroyWindow").Call(host)
 p:=edge.NewChromium();p.DataPath=filepath.Join(base,"MakerWorld")
 if e=os.MkdirAll(p.DataPath,0700);e!=nil{failPane(e.Error());return}
 if !p.Embed(host){failPane("Não foi possível iniciar WebView2.");return}
 settings,e:=p.GetSettings();if e!=nil{failPane(e.Error());return}
 _=settings.PutAreHostObjectsAllowed(false);_=settings.PutAreDevToolsEnabled(false)
 p.WebResourceRequestedCallback=func(req *edge.ICoreWebView2WebResourceRequest,args *edge.ICoreWebView2WebResourceRequestedEventArgs){
  raw,e:=req.GetUri();if e!=nil{return};u,e:=url.Parse(raw)
  if e!=nil||!makerSafeResource(u){
   response,e:=p.Environment().CreateWebResourceResponse([]byte("Blocked"),403,"Forbidden","Content-Type: text/plain")
   if e==nil{_=args.PutResponse(response)}
  }
 }
 p.AddWebResourceRequestedFilter("*",edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
 p.MessageCallback=func(raw string){
  if len(raw)>4096{return};if strings.HasPrefix(raw,"photo:"){u,e:=url.Parse(strings.TrimPrefix(raw,"photo:"));if e==nil&&makerPhotoURL(u){status.Photo=u.String();status.PhotoSequence++;report()};return};u,e:=url.Parse(raw)
  if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Hostname()!="makerworld.com"&&u.Hostname()!="www.makerworld.com"){return}
  status.URL=u.String();report()
 }
 p.Init("(()=>{let last='';function report(){if(location.href!==last){last=location.href;window.chrome.webview.postMessage(last)}}report();setInterval(report,500)})()")
 p.NavigationCompletedCallback=func(sender *edge.ICoreWebView2,args *edge.ICoreWebView2NavigationCompletedEventArgs){status.Loaded=true;report()}
 status.Ready=true;report()
 p.Navigate("https://makerworld.com/pt/search/models")
 var last makerPaneState
 showWindow:=user32.NewProc("ShowWindow");position:=user32.NewProc("SetWindowPos")
 apply:=func(){
  var state makerPaneState
  if !makerRead(filepath.Join(dir,"command.json"),&state){return}
  if state.Show&&(state.Width<50||state.Height<50||state.Width>20000||state.Height>20000||state.X<0||state.Y<0){return}
  // Reconcile native geometry even when the browser's CSS rectangle is unchanged.
  // Cross-process child windows can move during resize, restore and DPI changes.
  var client,actual struct{ Left,Top,Right,Bottom int32 }
  parentOK,_,_:=user32.NewProc("GetClientRect").Call(parent,uintptr(unsafe.Pointer(&client)))
  minimized,_,_:=user32.NewProc("IsIconic").Call(parent)
  width,height:=state.Width,state.Height
  if width>int(client.Right)-state.X{width=int(client.Right)-state.X}
  if height>int(client.Bottom)-state.Y{height=int(client.Bottom)-state.Y}
  visible,_,_:=user32.NewProc("IsWindowVisible").Call(host)
  if state.Show&&parentOK!=0&&minimized==0&&width>=50&&height>=50{
   got,_,_:=user32.NewProc("GetWindowRect").Call(host,uintptr(unsafe.Pointer(&actual)))
   // Map both corners to the parent's client coordinate space.
   user32.NewProc("MapWindowPoints").Call(0,parent,uintptr(unsafe.Pointer(&actual)),2)
   changed:=got==0||actual.Left!=int32(state.X)||actual.Top!=int32(state.Y)||actual.Right-actual.Left!=int32(width)||actual.Bottom-actual.Top!=int32(height)
   if changed{position.Call(host,0,uintptr(state.X),uintptr(state.Y),uintptr(width),uintptr(height),0x0014)}
   if rect,e:=p.GetController().GetBounds();e==nil&&(rect.Left!=0||rect.Top!=0||rect.Right!=int32(width)||rect.Bottom!=int32(height)){rect.Left=0;rect.Top=0;rect.Right=int32(width);rect.Bottom=int32(height);_=p.GetController().PutBounds(*rect)}
   _=p.NotifyParentWindowPositionChanged()
   if visible==0||!last.Show{_=p.Show();showWindow.Call(host,4)}
  }else if visible!=0||last.Show{_=p.Hide();showWindow.Call(host,0)}
  if state.Sequence!=last.Sequence{
   status.Loaded=false;report()
   switch state.Action{
   case "search":u:=url.URL{Scheme:"https",Host:"makerworld.com",Path:"/pt/search/models"};q:=url.Values{};q.Set("keyword",state.Query);u.RawQuery=q.Encode();p.Navigate(u.String())
   case "back":p.Eval("history.back()")
   case "forward":p.Eval("history.forward()")
   case "reload":p.Eval("location.reload()")
   case "photo":p.Eval(`(()=>{if(window.__printeiPhotoPick)return;window.__printeiPhotoPick=true;const old=document.documentElement.style.cursor;document.documentElement.style.cursor="crosshair";function stop(){window.__printeiPhotoPick=false;document.documentElement.style.cursor=old;document.removeEventListener("click",pick,true);document.removeEventListener("keydown",key,true)}function key(e){if(e.key==="Escape")stop()}function pick(e){const img=e.target.closest("img")||e.target.closest("picture")?.querySelector("img");if(!img)return;const src=img.currentSrc||img.src;if(!src||!src.startsWith("https:"))return;e.preventDefault();e.stopImmediatePropagation();stop();window.chrome.webview.postMessage("photo:"+src)}document.addEventListener("click",pick,true);document.addEventListener("keydown",key,true)})()` )
   }
  }
  last=state
 }
 apply()
 timer,_,_:=user32.NewProc("SetTimer").Call(0,0,150,0);if timer==0{failPane("Falha no controle do painel.");return}
 defer user32.NewProc("KillTimer").Call(0,timer)
 var msg makerMsg
 get:=user32.NewProc("GetMessageW");translate:=user32.NewProc("TranslateMessage");dispatch:=user32.NewProc("DispatchMessageW")
 for{
  n,_,_:=get.Call(uintptr(unsafe.Pointer(&msg)),0,0,0);if int32(n)<=0{return}
  if msg.Message==0x113&&msg.WParam==timer{if n,_,_:=isWindow.Call(parent);n==0{return};apply();continue}
  translate.Call(uintptr(unsafe.Pointer(&msg)));dispatch.Call(uintptr(unsafe.Pointer(&msg)))
 }
}
// Allow HTTPS assets from public CDN domains while preserving the local-app boundary.
func makerSafeResource(u *url.URL)bool{
 if u==nil{return false}
 if u.Scheme=="data"||u.Scheme=="blob"{return true}
 if u.Scheme!="https"||u.User!=nil{return false}
 host:=strings.ToLower(strings.TrimSuffix(u.Hostname(),"."))
 if host==""||!strings.Contains(host,".")||strings.HasSuffix(host,".localhost")||strings.HasSuffix(host,".local")||strings.HasSuffix(host,".internal")||strings.HasSuffix(host,".home.arpa"){return false}
 if ip:=net.ParseIP(host);ip!=nil{return false}
 // Prevent requests to local app and private endpoints, including via public DNS aliases.
 if host=="makerworld.bblmw.com"||host=="public-cdn.bblmw.com"||host=="csm.bblcdn.com"{return true}
 if makerPublicHost(host){return true}
 // Only add verified MakerWorld image/CDN families; keep other hosts blocked.
 for _,domain:=range []string{"makerworldcdn.com","bambulabcdn.com","bambulab.com.cn","bambulab.net","bambu-lab.cn","bblcdn.com","aliyuncs.com","alicdn.com","akamaized.net","cloudflare.net","cloudfront.net","amazonaws.com","amazonaws.com.cn","byteimg.com","ibytedtos.com","volces.com","volccdn.com","qcloud.com","myqcloud.com","imgix.net","cloudinary.com","images.unsplash.com","googleusercontent.com"}{
 if host==domain||strings.HasSuffix(host,"."+domain){return true}
 }
 return false
}
func makerPublicHost(host string)bool{
 host=strings.ToLower(strings.TrimSuffix(host,"."))
 for _,domain:=range []string{"makerworld.com","bambulab.com","bambulab.cn","bambu-lab.com","cloudfront.net","google.com","gstatic.com","googleapis.com","recaptcha.net","hcaptcha.com","cloudflare.com","amazonaws.com","aliyuncs.com","alicdn.com","stripe.com","apple.com"}{
 if host==domain||strings.HasSuffix(host,"."+domain){return true}
 }
 return false
}

func makerPhotoURL(u *url.URL)bool{
 if u==nil||u.Scheme!="https"||u.User!=nil||(u.Port()!=""&&u.Port()!="443"){return false}
 h:=strings.ToLower(u.Hostname());for _,d:=range []string{"bblmw.com","bblcdn.com","makerworld.com","bambulab.com","makerworldcdn.com","bambulabcdn.com"}{if h==d||strings.HasSuffix(h,"."+d){return true}};return false
}
