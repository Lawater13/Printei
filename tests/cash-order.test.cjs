const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync('app/index.html','utf8');
function part(a,b){
 const start=html.indexOf(a),end=html.indexOf(b,start);
 assert.ok(start>=0&&end>start);
 return html.slice(start,end);
}
function setup(received=0){
 const job={id:'t',name:'Tiara Dourada',orderQty:1,orderValue:7,hours:1,status:'Pendente'};
 const cash=received?[{id:'old',orderId:'t',type:'in',date:'2026-12-31',description:'Sinal',amount:received}]:[];
 const data={jobs:[job],cash},fields={},alerts=[];
 const el=id=>fields[id]??={value:'',dispatchEvent(){},focus(){},addEventListener(){},replaceChildren(){this.children=[]},append(x){this.children.push(x)}};
 for(const [k,v] of Object.entries({Order:'t',Amount:'14',Type:'in',Method:'Pix',Date:'2026-12-31',Description:job.name}))el('cash'+k).value=v;
 const ctx={data,document:{getElementById:el},money:String,alert:m=>alerts.push(m),manausToday:()=>'2026-12-31',uid:()=>'new',save(){},entryOpen(){},renderCash(){},reset(){},queueMicrotask,Event,
 text:(tag,label)=>label,button:(label,run)=>({label,run}),editJob:id=>{ctx.editingJob=id;el('jobDialog').open=true;el('jobHours').value=job.hours}};
 vm.runInNewContext(part('const el=id=>document.getElementById(id), cents=', 'function refreshCategories')+part('function extraUnit226','function filtered()')+part("el('cashForm').onsubmit=",'window.printeiUnifiedReceive='),ctx);
 ctx.showOrder();
 return {ctx,job,data,alerts,el,submit:()=>el('cashForm').onsubmit({preventDefault(){}})};
}
test('Tiara: bloqueia excesso, sugere duas sem salvar e só recebe após confirmar',async()=>{
 const {job,el,submit,data,alerts}=setup();
 submit();assert.equal(alerts.length,1);assert.equal(data.cash.length,0);
 el('cashOrderInfo').children.find(x=>x.label?.startsWith('+ 1')).run();
 await Promise.resolve();
 assert.equal(el('orderQty').value,2);assert.equal(el('orderValue').value,'14.00');assert.equal(el('jobHours').value,'2.00');
 assert.equal(job.orderValue,7);assert.equal(job.orderQty,1);assert.equal(data.cash.length,0);
 job.orderValue=Number(el('orderValue').value);job.orderQty=el('orderQty').value;
 submit();assert.equal(data.cash.length,1);assert.equal(data.cash[0].amount,1400);assert.equal(data.cash[0].orderId,job.id);
 submit();assert.equal(data.cash.length,1);
});
test('Saldo desconta pagamentos anteriores inclusive após aumento de quantidade',()=>{
 const {job,el,submit,data,alerts}=setup(700);
 job.orderValue=14;job.orderQty=2;submit();assert.equal(alerts.length,1);
 el('cashAmount').value='7';submit();assert.deepEqual(Array.from(data.cash,x=>x.amount),[700,700]);
});
test('Evita sugestão automática para preço não divisível, produção iniciada ou orçamento',()=>{
 const {job,ctx}=setup();
 for(const change of [{orderQty:3},{productionStarted:true},{productionProgress:[{}]},{quoteDetails:{items:[{}]}},{externalSale:true},{status:'Cancelado'}])assert.equal(ctx.extraUnit226({...job,...change}),null);
});
