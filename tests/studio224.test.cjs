const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const part=(a,b)=>{const start=html.indexOf(a),end=html.indexOf(b,start);assert.ok(start>=0&&end>start,a);return html.slice(start,end)};
const c={};
vm.runInNewContext(part('function normalizedPrefs','let prefs=defaults')+part('function matchOrder224','function renderOrders')+part('function originalJobCycles','function queue(exclude)')+part('function bedTotal','function bedSourceRecord')+part('const defaults={normal:', 'function dayStart'),c);
test('preferências válidas e recuperação de configuração ilegível',()=>{
 const pref=c.normalizedPrefs({time:'14:45',density:'compact',alarm:'off',motion:true});
 assert.equal(pref.time,'14:45');assert.equal(pref.density,'compact');assert.equal(pref.alarm,'off');assert.ok(pref.motion);
 assert.equal(c.normalizedPrefs({time:'24:30'}).time,'09:00');assert.equal(c.normalizedPrefs(null).alarm,'auto');
});
test('pedidos combinam cliente e peça, com ou sem acentos',()=>{
 const j={name:'Chaveiro dourado',clientName:'Léia'};
 assert.ok(c.matchOrder224(j,'leia CHAVEIRO'));assert.ok(c.matchOrder224(j,''));assert.ok(!c.matchOrder224(j,'colar'));
});
test('tempo total de quatro peças reflete no planejamento e preserva progresso',()=>{
 const j={name:'Chaveiro',hours:0,orderQty:4,productionProgress:[{name:'Chaveiro',done:1,perBed:2,bedHours:0}]};
 const adjusted=c.byTotal(c.plansFor(j,'job'),3);
 assert.equal(adjusted[0].bedHours,1.5);assert.equal(c.bedTotal(adjusted),3);assert.equal(j.productionProgress[0].bedHours,0);
 const cycles=c.jobCycles({...j,productionProgress:adjusted});assert.equal(cycles[0].qty,2);assert.equal(c.cycleHours(cycles[0]),2.25);
});
test('orçamentos com múltiplos itens usam os tempos ajustados sem modificar valores',()=>{
 const j={orderValue:100,quoteDetails:{items:[{name:'A',quantity:2,printHoursPerUnit:1},{name:'B',quantity:1,printHoursPerUnit:1}]}};
 const before=JSON.stringify(j);const plans=c.byTotal(c.plansFor(j,'job'),6);
 assert.equal(c.bedTotal(plans),6);assert.equal(c.jobCycles({...j,productionProgress:plans})[1].hours,2);assert.equal(JSON.stringify(j),before);
});
test('disponibilidade valida horários e margens',()=>{
 assert.equal(c.settings({setup:20,margin:10}).setup,20);
 assert.throws(()=>c.settings({margin:101}));assert.throws(()=>c.settings({exceptions:'2026-12-30 = 18:00-17:00'}));
});
test('formulário preserva campos de cliente, prazo, quantidade, caixa e alarme',()=>{
 const job=part('<form autocomplete="off" id="job">','</form>');
 for(const name of ['clientId','name','orderQty','orderValue','hours','deadline','date','reminder','isOrder'])assert.equal(job.split('name="'+name+'"').length,2);
 for(const id of ['printerSettings','plannerSettings','plannerSave','themeToggle','printerConnect','cashPlot','jobSubmit','jobDialog','orderSchedule224','preferences224'])assert.equal(html.split('id="'+id+'"').length,2,id);
});
