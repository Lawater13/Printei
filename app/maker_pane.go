package main

import (
 "encoding/json"
 "errors"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "github.com/jchv/go-webview2"
 "github.com/jchv/go-webview2/pkg/edge"
)

func installMakerPane(w webview2.WebView,root string){
 var pane *edge.Chromium
 var visible bool
 var creating bool
 _=w.Bind("makerPaneLayout",func(show bool,x,y,width,height int) error {
  if !show {if pane!=nil&&visible{_ = pane.Hide();visible=false};return nil}
  if x<0||y<0||width<50||height<50||width>20000||height>20000{return errors.New("Área inválida")}
  if creating{return nil}
  if pane==nil {
   creating=true
   w.Dispatch(func(){
   defer func(){creating=false}()
   err:=func()error{
   p:=edge.NewChromium()
   p.DataPath=filepath.Join(root,"Printei-WebView2-Test","MakerWorld")
   if e:=os.MkdirAll(p.DataPath,0700);e!=nil{return e}
   if !p.Embed(uintptr(w.Window())){return errors.New("Não foi possível iniciar o navegador")}
   _=p.Hide()
   settings,e:=p.GetSettings();if e!=nil{return e}
   _=settings.PutAreHostObjectsAllowed(false)
   _=settings.PutAreDevToolsEnabled(false)
   p.WebResourceRequestedCallback=func(req *edge.ICoreWebView2WebResourceRequest,args *edge.ICoreWebView2WebResourceRequestedEventArgs){
    raw,e:=req.GetUri();if e!=nil{return};u,e:=url.Parse(raw)
    if e!=nil||u.Scheme!="https"||!makerPublicHost(u.Hostname()){
      response,e:=p.Environment().CreateWebResourceResponse([]byte("Blocked"),403,"Forbidden","Content-Type: text/plain")
      if e==nil{_=args.PutResponse(response)}
    }
   }
   p.AddWebResourceRequestedFilter("*",edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
   p.MessageCallback=func(raw string){
    if len(raw)>4096{return};u,e:=url.Parse(raw)
    if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Hostname()!="makerworld.com"&&u.Hostname()!="www.makerworld.com"){return}
    b,_:=json.Marshal(u.String());w.Dispatch(func(){w.Eval("window.printeiMakerCurrent?.("+string(b)+")")})
   }
   p.Init("(()=>{let last='';function report(){if(location.href!==last){last=location.href;window.chrome.webview.postMessage(last)}}report();setInterval(report,500)})()")
   p.NavigationCompletedCallback=func(sender *edge.ICoreWebView2,args *edge.ICoreWebView2NavigationCompletedEventArgs){
    w.Dispatch(func(){w.Eval("window.printeiMakerLoaded?.(true)")})
   }
   pane=p;p.Navigate("https://makerworld.com/pt/search/models")
   return nil
   }()
   if err!=nil{b,_:=json.Marshal(err.Error());w.Eval("window.printeiMakerInitFailed?.("+string(b)+")");return}
   w.Eval("window.printeiMakerInitialized?.()")
   })
   return nil
  }
  rect,e:=pane.GetController().GetBounds();if e!=nil{return e}
  rect.Left=int32(x);rect.Top=int32(y);rect.Right=int32(x+width);rect.Bottom=int32(y+height)
  if e=pane.GetController().PutBounds(*rect);e!=nil{return e}
  if !visible{if e=pane.Show();e!=nil{return e};visible=true}
  return nil
 })
 _=w.Bind("makerPaneAction",func(action,query string)error{
  if pane==nil{return errors.New("Navegador ainda não iniciado")}
  switch action{
  case "search":if len(query)>500{return errors.New("Pesquisa longa demais")};u:=url.URL{Scheme:"https",Host:"makerworld.com",Path:"/pt/search/models"};q:=url.Values{};q.Set("keyword",query);u.RawQuery=q.Encode();pane.Navigate(u.String())
  case "back":pane.Eval("history.back()")
  case "forward":pane.Eval("history.forward()")
  case "reload":pane.Eval("location.reload()")
  default:return errors.New("Ação inválida")
  }
  return nil
 })
}
func makerPublicHost(host string)bool{
 host=strings.ToLower(strings.TrimSuffix(host,"."))
 for _,domain:=range []string{"makerworld.com","bambulab.com","bambulab.cn","bambu-lab.com","cloudfront.net","google.com","gstatic.com","googleapis.com","recaptcha.net","hcaptcha.com","cloudflare.com","amazonaws.com","aliyuncs.com","alicdn.com","stripe.com","apple.com"}{
 if host==domain||strings.HasSuffix(host,"."+domain){return true}
 }
 return false
}
