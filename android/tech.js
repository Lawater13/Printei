
(()=>{document.documentElement.classList.add("tech-ui");const e=id=>document.getElementById(id),d=document.querySelector(".am-home");if(!d)return;const heading=d.querySelector(".am-intro h2");if(heading)heading.textContent="Visão geral";const newBtn=e("amNew");if(newBtn)newBtn.textContent="+ Novo pedido";function label(text,before){const el=document.createElement("div");el.className="tech-label";el.textContent=text;before?.before(el)}label("Financeiro",d.querySelector(".am-hero"));label("Produção e estoque",e("amTiles"));const panel=document.createElement("div");panel.className="tech-machine";panel.innerHTML='<div><strong>Bambu Lab A1 mini</strong><small>Telemetria direta disponível no PC</small></div><button class="secondary" type="button">Produção</button>';panel.querySelector("button").onclick=()=>tab("printerProduction");e("amTiles").after(panel);const sync=e("androidSyncStatus");function state(){if(!sync)return;const text=e("cloudIndicator")?.textContent||"";sync.dataset.online=String(/^Nuvem · sincronizado às/.test(text));}state();setInterval(state,1500);
})();
/* Android-only Printei pickers; original controls remain the source of truth. */
(()=>{
const dialog=document.createElement("dialog");dialog.id="printeiPicker";dialog.setAttribute("aria-labelledby","printeiPickerTitle");
dialog.innerHTML='<div class="pp-head"><strong id="printeiPickerTitle"></strong><button type="button" class="secondary" aria-label="Fechar">×</button></div><div class="pp-content"></div>';
document.body.append(dialog);
const title=dialog.querySelector("strong"),host=dialog.querySelector(".pp-content");
dialog.querySelector(".pp-head button").onclick=()=>dialog.close();
let active=null;
const controls=new Map();
function makeButton(label,fn,cls){const b=document.createElement("button");b.type="button";b.textContent=label;if(cls)b.className=cls;b.onclick=fn;return b}
function displayDate(v){return /^\d{4}-\d{2}-\d{2}$/.test(v)?v.split("-").reverse().join("/"):"Selecionar data"}
function sync(el,b){const isDate=el.type==="date";const label=isDate?displayDate(el.value):(el.selectedOptions[0]?.textContent||"Selecionar");if(b.firstChild.textContent!==label)b.firstChild.textContent=label;b.disabled=el.disabled;b.hidden=el.hidden||el.style.display==="none";}
function commit(el,v){el.value=v;el.dispatchEvent(new Event("input",{bubbles:true}));el.dispatchEvent(new Event("change",{bubbles:true}));const b=controls.get(el);if(b)sync(el,b);dialog.close()}
function labelFor(el){return el.labels?.[0]?.textContent?.trim()||el.getAttribute("aria-label")|| (el.type==="date"?"Selecionar data":"Selecionar opção")}
function open(el){if(el.disabled)return;active=el;title.textContent=labelFor(el);host.replaceChildren();if(el.type==="date")calendar(el);else options(el);dialog.showModal()}
function options(el){const search=document.createElement("input");search.type="search";search.placeholder="Buscar opção…";search.setAttribute("aria-label","Buscar opção");const list=document.createElement("div");list.className="pp-options";if(el.options.length>5||el.id==="calcClient")host.append(search);host.append(list);
function draw(){list.replaceChildren();const q=search.value.toLocaleLowerCase("pt-BR").normalize("NFD").replace(/[\u0300-\u036f]/g,"");for(const o of el.options){if(o.hidden||o.disabled||o.parentElement?.disabled)continue;const name=o.textContent.trim();if(!name.toLocaleLowerCase("pt-BR").normalize("NFD").replace(/[\u0300-\u036f]/g,"").includes(q))continue;const b=makeButton(name,()=>commit(el,o.value),"pp-option");b.setAttribute("aria-pressed",String(o.selected));list.append(b)}if(!list.children.length){const p=document.createElement("p");p.className="muted";p.textContent="Nenhuma opção encontrada.";list.append(p)}}search.oninput=draw;draw()}
function calendar(el){const now=new Date();const today=new Intl.DateTimeFormat("en-CA",{timeZone:"America/Manaus",year:"numeric",month:"2-digit",day:"2-digit"}).format(now);const initial=/^\d{4}-\d{2}-\d{2}$/.test(el.value)?el.value:today;let y=Number(initial.slice(0,4))||now.getFullYear(),m=(Number(initial.slice(5,7))||now.getMonth()+1)-1;
const bar=document.createElement("div");bar.className="pp-calhead";const caption=document.createElement("strong");bar.append(makeButton("‹",()=>move(-1),"secondary"),caption,makeButton("›",()=>move(1),"secondary"));host.append(bar);const grid=document.createElement("div");grid.className="pp-calendar";host.append(grid);const foot=document.createElement("div");foot.className="pp-foot";foot.append(makeButton("Limpar",()=>commit(el,""),"secondary"),makeButton("Hoje",()=>{if(valid(today))commit(el,today)},"secondary"));host.append(foot);
function valid(v){return (!el.min||v>=el.min)&&(!el.max||v<=el.max)}
function move(n){const d=new Date(y,m+n,1);y=d.getFullYear();m=d.getMonth();draw()}
function draw(){caption.textContent=new Intl.DateTimeFormat("pt-BR",{month:"long",year:"numeric"}).format(new Date(y,m,1));grid.replaceChildren();for(const name of ["D","S","T","Q","Q","S","S"]){const d=document.createElement("span");d.textContent=name;grid.append(d)}for(let i=0;i<new Date(y,m,1).getDay();i++)grid.append(document.createElement("span"));for(let d=1;d<=new Date(y,m+1,0).getDate();d++){const v=[String(y).padStart(4,"0"),String(m+1).padStart(2,"0"),String(d).padStart(2,"0")].join("-");const b=makeButton(String(d),()=>commit(el,v),"pp-day");b.disabled=!valid(v);b.setAttribute("aria-label",displayDate(v));b.setAttribute("aria-pressed",String(v===el.value));if(v===today)b.classList.add("pp-today");grid.append(b)}}draw()}
function enhance(){for(const el of document.querySelectorAll("#calculator select:not([multiple]),#calculator input[type=date]")){if(controls.has(el))continue;const b=makeButton("",()=>open(el),"pp-trigger");const value=document.createElement("span"),icon=document.createElement("span");icon.className="pp-icon";icon.textContent=el.type==="date"?"▦":"⌄";icon.setAttribute("aria-hidden","true");b.append(value,icon);b.setAttribute("aria-haspopup","dialog");b.setAttribute("aria-label",labelFor(el));el.after(b);el.classList.add("pp-original");el.tabIndex=-1;el.setAttribute("aria-hidden","true");el.addEventListener("change",()=>sync(el,b));controls.set(el,b);sync(el,b)}for(const [el,b] of controls){if(!el.isConnected){b.remove();controls.delete(el)}else sync(el,b)}}
enhance();setInterval(enhance,350);
dialog.addEventListener("close",()=>{controls.get(active)?.focus({preventScroll:true});active=null});
})();

async function androidExportQuote(blob,name,save){
 const b64=await new Promise((resolve,reject)=>{const reader=new FileReader();reader.onerror=()=>reject(new Error("Falha ao preparar PDF"));reader.onload=()=>resolve(String(reader.result).split(",")[1]);reader.readAsDataURL(blob)});
 const error=window.PrinteiAndroid.exportPdf(name,b64,Boolean(save));if(error)throw new Error(error);
}
(()=>{const b=document.getElementById("quoteOpen");if(b)b.textContent="PDF / WhatsApp";const form=document.getElementById("quoteForm"),save=document.getElementById("quoteSavePdf");if(form&&save)form.addEventListener("submit",()=>{queueMicrotask(()=>{save.disabled=document.getElementById("quoteGenerate").disabled})});const generate=document.getElementById("quoteGenerate");if(generate&&save)new MutationObserver(()=>{save.disabled=generate.disabled}).observe(generate,{attributes:true,attributeFilter:["disabled"]});})();

/* Receipt: derive from the actual synchronized cash record; no new cash entry. */
(()=>{
const d=document.createElement("dialog");d.id="androidReceiptDialog";
d.innerHTML='<form style="margin:0;padding:0;border:0"><div class="item"><h2>Recibo de pagamento</h2><button type="button" class="secondary" data-r-close>×</button></div><p class="muted" data-r-id></p><label>Pagador</label><input data-r-client required maxlength="150"><label>Emitente / razão social</label><input data-r-issuer required maxlength="150" placeholder="Nome ou razão social"><label>CPF/CNPJ do emitente (opcional)</label><input data-r-doc maxlength="24"><div data-r-info></div><p class="muted">Comprovante de pagamento. Não substitui nota fiscal.</p><div class="actions"><button type="submit">Enviar pelo WhatsApp</button><button type="submit" class="secondary" data-r-save>Salvar PDF</button></div></form>';
document.body.append(d);const q=s=>d.querySelector(s),form=q("form");let id="",busy=false;
q("[data-r-close]").onclick=()=>d.close();
const payments=()=>Array.isArray(data.cash)?data.cash.filter(x=>x&&x.type==="in"&&x.category==="Venda"&&Number.isSafeInteger(x.amount)&&x.amount>0):[];
function info(id){const x=payments().find(x=>x.id===id);if(!x)return null;const j=(data.jobs||[]).find(j=>j.id===x.orderId);const client=j&&(clientRecords().find(c=>c.id===j.clientId)?.name||j.clientName||j.quoteDetails?.clientName)||"";const received=j?payments().filter(p=>p.orderId===j.id).reduce((n,p)=>n+p.amount,0):null;const total=j?Math.round(Number(j.orderValue)*100):null;const balance=Number.isSafeInteger(total)&&received!==null?Math.max(0,total-received):null;return {x,j,client,received,total,balance,number:"REC-"+String(x.id),date:String(x.date).split("-").reverse().join("/")}}
const fmt=n=>money(n/100);
window.androidReceipt=paymentId=>{const v=info(paymentId);if(!v){alert("Pagamento indisponível.");return}if(d.open)return;id=paymentId;q("[data-r-id]").textContent=v.number;q("[data-r-client]").value=v.client;q("[data-r-issuer]").value=localStorage.getItem("android-receipt-issuer")||"";q("[data-r-doc]").value=localStorage.getItem("android-receipt-doc")||"";q("[data-r-info]").textContent="Recebido: "+fmt(v.x.amount)+" · "+v.date+" · "+(v.x.method||"Não informado")+(v.balance===null?"":" · Saldo atual: "+fmt(v.balance));d.showModal()};
form.onsubmit=async e=>{e.preventDefault();if(busy)return;const v=info(id);if(!v){alert("Pagamento removido ou alterado.");return}const payer=q("[data-r-client]").value.trim(),issuer=q("[data-r-issuer]").value.trim(),doc=q("[data-r-doc]").value.trim();if(!payer||!issuer){alert("Informe pagador e emitente.");return}busy=true;for(const b of form.querySelectorAll("button[type=submit]"))b.disabled=true;try{
localStorage.setItem("android-receipt-issuer",issuer);localStorage.setItem("android-receipt-doc",doc);
const c=document.createElement("canvas");c.width=1488;c.height=2105;const x=c.getContext("2d");x.scale(2.5,2.5);
const rect=(a,b,w,h,color,r=0)=>{x.fillStyle=color;x.beginPath();x.roundRect(a,b,w,h,r);x.fill()};
const txt=(value,a,b,size=13,color="#241f30",bold=false)=>{x.font=(bold?"bold ":"")+" "+size+"px Arial";x.fillStyle=color;x.fillText(String(value),a,b,523)};
rect(0,0,595.2,842,"#fff");rect(0,0,595.2,100,"#212121");rect(0,100,595.2,4,"#9333ea");
const logo=new Image();logo.src="/logo.svg";await logo.decode();x.drawImage(logo,36,22,56,56);txt("Printei Hub",105,48,25,"#fff",true);txt("Impressão 3D",105,68,11,"#ddd");
txt("RECIBO DE PAGAMENTO",36,144,23,"#241f30",true);txt(v.number,36,168,10,"#62596f");
rect(36,190,523,90,"#7836c4",10);txt("VALOR RECEBIDO",51,215,12,"#fff",true);txt(fmt(v.x.amount),51,256,34,"#fff",true);
let y=312;
function field(label,value){txt(label,36,y,10,"#754395",true);y+=20;for(const line of quotePdfWrap(x,value,523,14).slice(0,4)){txt(line,36,y,14);y+=18}y+=13}
field("PAGADOR",payer);field("EMITENTE",issuer+(doc?" · "+doc:""));field("REFERENTE A",v.j?.name||v.x.description);field("PAGAMENTO",v.date+" · "+(v.x.method||"Não informado"));if(v.balance!==null)field("SITUAÇÃO ATUAL DO PEDIDO",v.balance===0?"Quitado · saldo R$ 0,00":"Pagamento parcial · saldo "+fmt(v.balance));
for(const line of quotePdfWrap(x,"Declaramos o recebimento do valor acima referente à movimentação identificada neste recibo.",523,12)){txt(line,36,y,12);y+=17}
txt("Emitido em "+manausToday().split("-").reverse().join("/"),36,y+15,11,"#62596f");rect(36,795,523,1,"#ddd8e8");txt("Comprovante de pagamento · Não substitui nota fiscal.",36,815,10,"#62596f");
const jpeg=await new Promise(resolve=>c.toBlob(resolve,"image/jpeg",.95));if(!jpeg)throw new Error("Falha ao gerar recibo");
const pdf=pdfPages([{jpeg:new Uint8Array(await jpeg.arrayBuffer()),w:c.width,h:c.height}]);const name=("Recibo - "+payer+" - "+v.date.replaceAll("/","-")+" - "+v.number+".pdf").replace(/[<>:"/\\|?*]/g,"-");
await androidExportQuote(pdf,name,e.submitter===q("[data-r-save]"));d.close()
}catch(err){alert(err.message||"Não foi possível emitir o recibo.")}finally{busy=false;for(const b of form.querySelectorAll("button[type=submit]"))b.disabled=false}};
})();
