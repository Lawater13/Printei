const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const part=(start,end)=>html.slice(html.indexOf(start),html.indexOf(end,html.indexOf(start)));
function setup(choice='date'){
 const q={id:'q',clientId:'a',title:'Chaveiro',delivery:'2026-12-31',productionConfirmed:true,total:37.12};
 const data={jobs:[],quotes:[q,{id:'other',delivery:'2026-12-31'}],cash:[{amount:100}]};
 const fields={calcDelivery:{value:q.delivery},quoteDelivery:{value:q.delivery}};
 const ctx={data,fields,currentQuoteId:'q',quoteBusy:false,window:{},alert(){},renderSavedQuotes(){},renderCalendar(){ctx.count++},count:0,quoteStatus(){},showScheduleToast(){},confirmPrintei:async()=>true,$:k=>fields[k]||{value:'all'},printeiStorage:{setItem(k,v){ctx.saved=JSON.parse(v)}},document:{body:{append(){}},createElement:()=>({setAttribute(){},querySelector:()=>({}),remove(){},showModal(){this.returnValue=choice;this.onclose()}})}};
 vm.runInNewContext(part('function savedQuoteList','function quoteStatus')+part('function agendaPlans()', '\n')+part('async function removeAgendaPlan', "$('saveQuote').onclick"),ctx);
 return ctx;
}
test('retirar da agenda mantém orçamento, limpa prazo e libera reserva',async()=>{
 const c=setup();assert.equal(c.agendaPlans().length,2);
 assert.equal(await c.removeAgendaPlan('q'),true);
 assert.equal(c.count,1);assert.equal(c.fields.calcDelivery.value,'');
 assert.equal(c.saved.quotes[0].total,37.12);assert.equal(c.saved.quotes[0].productionConfirmed,false);
 c.data.quotes=c.saved.quotes;assert.equal(c.agendaPlans().length,1);assert.equal(c.agendaPlans()[0].id,'other');
});
test('exclusão confirmada remove só o orçamento selecionado',async()=>{
 const c=setup('delete');await c.removeAgendaPlan('q');
 assert.equal(c.saved.quotes.length,1);assert.equal(c.saved.quotes[0].id,'other');assert.equal(c.saved.cash[0].amount,100);assert.equal(c.currentQuoteId,null);
});
test('cancelamento e falha de gravação mantêm agendamento',async()=>{
 for(const choice of ['cancel','date','delete']){
  const c=setup(choice);c.confirmPrintei=async()=>false;
  c.printeiStorage.setItem=()=>{throw Error('offline')};
  assert.equal(await c.removeAgendaPlan('q'),false);assert.equal(c.agendaPlans().length,2);assert.equal(c.count,0);
 }
});
test('pedido vinculado ou impressão monitorada impede exclusão',async()=>{
 for(const live of [false,true]){
  const c=setup('delete');
  if(live)c.data.plannerLiveBinding={kind:'quote',id:'q'};
  else c.data.jobs.push({quoteDetails:{quoteId:'q'}});
  assert.equal(await c.removeAgendaPlan('q'),false);assert.equal(c.saved,undefined);
 }
});
