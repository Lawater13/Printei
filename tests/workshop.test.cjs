const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const ctx={};
vm.runInNewContext(html.slice(html.indexOf('function workshopWeek('),html.indexOf('function workshopOverview(')),ctx);
test('semana cruza ano, sem duplicar orçamento convertido e sem cancelados',()=>{
 const jobs=[{status:'Pendente',deadline:'2027-01-01T10:00',quoteDetails:{quoteId:'a'}},{status:'Cancelado',deadline:'2027-01-01T11:00'}];
 const quotes=[{id:'a',delivery:'2027-01-01'},{id:'b',delivery:'2026-12-31'}];
 const days=ctx.workshopWeek('2026-12-30',jobs,quotes);
 assert.equal(days.length,7);assert.equal(days[1].plans,1);assert.equal(days[2].orders,1);assert.equal(days[2].plans,0);assert.equal(days[6].date,'2027-01-05');
});
test('saldo diário do mês em centavos, inclusive dias sem movimento',()=>{
 const rows=[{date:'2026-11-30',type:'in',amount:5000},{date:'2026-12-01',type:'in',amount:27699},{date:'2026-12-03',type:'out',amount:11235}];
 assert.deepEqual([...ctx.monthlyLine('2026-12-03',rows)],[0,27699,27699,16464]);
 assert.deepEqual([...ctx.monthlyLine('2027-01-01',rows)],[0,0]);
});
test('atalhos e recursos da página inicial permanecem disponíveis',()=>{
 const home=html.split('<section id="home">')[1].split('</section>')[0];
 for(const label of ['openQuickSale()','newOrder()','workshopWeek','homeTitheReturn','printerRefresh','restore','dashBalance'])assert.ok(home.includes(label));
 assert.match(html,/selectDay\(x.date\)/);
});
