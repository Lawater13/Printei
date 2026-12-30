const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const snippet=(a,b)=>html.slice(html.indexOf(a),html.indexOf(b,html.indexOf(a)));
function setup(){
 let i=0;
 const data={cash:[],spools:[],jobs:[],supplyMoves:[],supplyPurchases:[]};
 const ctx={data,uid:()=>String(++i),c:{colorName:{value:'Preto'}},moves:()=>data.supplyMoves,cash:()=>data.cash,purchases:()=>data.supplyPurchases};
 vm.runInNewContext([snippet('function purchaseAmounts','function totals()'),snippet('function purchaseCash','function resetBuy'),snippet('function canReclassify','c.priceMode.onchange='),snippet('function recordSupplyMove','function save()')].join('\n'),ctx);
 return ctx;
}
test('total de 200 sacolas preserva centavos, frete separado e edição sem duplicar',()=>{
 const {purchaseAmounts,applyBuy,data}=setup();
 const a={id:'a',description:'Sacolas',category:'Embalagens',...purchaseAmounts(200,6615,'total',300)};
 applyBuy(a);assert.equal(a.total,6915);
 const ids=data.cash.map(x=>x.id);
 const b={...a,...purchaseAmounts(10,100,'unit',100)};
 applyBuy(b,a);assert.deepEqual(data.cash.map(x=>x.id),ids);assert.equal(data.cash[0].amount,1000);
 applyBuy({...b,...purchaseAmounts(10,850,'total',0)},b);
 assert.equal(data.cash.length,1);assert.equal(data.cash[0].id,ids[0]);assert.equal(data.cash[0].amount,850);
 assert.equal(data.supplyPurchases.length,1);
});
test('bobinas e saldo consumido preservados ao corrigir compra',()=>{
 const {purchaseAmounts,applyBuy,data,canReclassify}=setup();
 const a={id:'b',category:'Filamentos',weight:1000,spoolIds:[],date:'2026-12-01',...purchaseAmounts(3,10000,'total',0)};
 applyBuy(a);assert.equal(canReclassify(a),true);
 data.spools[1].remaining=500;assert.equal(canReclassify(a),false);
 applyBuy({...a,...purchaseAmounts(3,10100,'total',1)},a);
 assert.equal(data.spools.length,3);assert.equal(data.spools[1].remaining,500);
 assert.equal(data.supplyMoves.reduce((s,x)=>s+x.cost,0),10101);
 assert.equal(data.spools.reduce((s,x)=>s+Math.round(x.price*100),0),10101);
});
test('reclassificar compra sem uso retira só as bobinas da compra',()=>{
 const {purchaseAmounts,applyBuy,data}=setup();
 const a={id:'b',category:'Filamentos',weight:1000,spoolIds:[],date:'2026-12-01',...purchaseAmounts(1,6615,'unit',0)};
 applyBuy(a);const id=data.cash[0].id;
 applyBuy({...a,category:'Embalagens',spoolIds:[],...purchaseAmounts(200,6615,'total',0)},a);
 assert.equal(data.spools.length,0);assert.equal(data.supplyMoves.length,0);
 assert.equal(data.cash[0].id,id);assert.equal(data.cash[0].amount,6615);
});
for(const type of ['in','out'])test('edição do Caixa mantém ID e data de registro '+type,()=>{
 const prior={type,id:'c',amount:200,recordedAt:'original'},data={cash:[prior]};
 const fields={cashForm:{},cashType:type,cashAmount:12.34,cashDate:'2026-12-01',cashDescription:'Novo',cashCategory:type==='in'?'Venda':'Energia',cashMethod:'Pix',cashOrder:''};
 const ctx={data,el:k=>k==='cashForm'?fields[k]:{value:fields[k]},editing:'c',editingSnapshot:JSON.stringify(prior),rows:()=>data.cash,cents:n=>Math.round(n*100),safeDate:()=>true,manausToday:()=>'2026-12-30',save(){},reset(){},entryOpen(){},renderCash(){}};
 vm.runInNewContext(snippet('const categories={in:', 'function refreshCategories')+snippet("el('cashForm').onsubmit=", 'window.printeiUnifiedReceive='),ctx);
 fields.cashForm.onsubmit({preventDefault(){}});
 assert.equal(data.cash.length,1);assert.equal(data.cash[0].id,'c');assert.equal(data.cash[0].recordedAt,'original');assert.equal(data.cash[0].amount,1234);
});
