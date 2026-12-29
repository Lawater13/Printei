const {test}=require('node:test');
const assert=require('node:assert/strict');
const {readFileSync}=require('node:fs');
const {runInNewContext}=require('node:vm');
const html=readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const source=html.match(/<script id="quickSale214Core">([\s\S]*?)<\/script>/)[1];
const build=runInNewContext(source+'\nprinteiQuickSaleRecord');
function input(overrides={}){return {jobs:[],cash:[],old:null,list:[{name:'Chaveiro',qty:3,unit:10}],date:'2026-12-28',paidDate:'2026-12-28',clientId:'',clientName:'',received:0,total:3000,method:'Pix',id:'sale1',cashId:'cash1',recordedAt:'2026-12-28T16:00:00Z',...overrides}}
test('venda à vista não cria agenda ou produção e registra caixa',()=>{const r=build(input({received:3000}));assert.equal(r.nextJobs.length,1);const j=r.nextJobs[0];assert.equal(j.orderValue,30);assert.equal(j.status,'Concluído');assert.equal(j.externalSale,true);assert.equal(j.deadline,'');assert.equal(j.hours,0);assert.equal(r.cash[0].amount,3000);assert.equal(r.cash[0].orderId,j.id)});
test('venda não paga fica a receber sem caixa',()=>{const r=build(input());assert.equal(r.nextJobs[0].orderValue,30);assert.equal(r.cash.length,0)});
test('pagamento parcial armazena somente centavos recebidos',()=>{const r=build(input({received:1250}));assert.equal(r.cash[0].amount,1250);assert.equal(r.nextJobs[0].orderValue*100-r.cash[0].amount,1750)});
test('edição preserva identificação e caixa, sem duplicar recebimentos',()=>{const first=build(input({received:1250}));const old=first.nextJobs[0];const r=build(input({jobs:first.nextJobs,cash:first.cash,old,total:2000,list:[{name:'Chaveiro',qty:2,unit:10}]}));assert.equal(r.nextJobs.length,1);assert.equal(r.nextJobs[0].id,old.id);assert.equal(r.nextJobs[0].orderValue,20);assert.equal(r.cash.length,1);assert.equal(r.cash[0].amount,1250);assert.equal(first.nextJobs[0].orderValue,30)});
test('novas vendas preservam registros anteriores e múltiplos itens',()=>{const oldJob={id:'pedido',name:'Peça',status:'Pendente'},oldCash={id:'old',amount:1000};const r=build(input({jobs:[oldJob],cash:[oldCash],list:[{name:'Chaveiro',qty:2,unit:10},{name:'Suporte',qty:1,unit:30}],total:5000}));assert.equal(r.nextJobs.length,2);assert.equal(r.nextJobs[0],oldJob);assert.equal(r.nextJobs[1].orderQty,3);assert.equal(r.nextJobs[1].orderValue,50);assert.equal(r.cash[0],oldCash)});
