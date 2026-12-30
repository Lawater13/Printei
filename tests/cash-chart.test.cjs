const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const ctx={};
vm.runInNewContext(html.slice(html.indexOf('function monthSeries('),html.indexOf('function workshopOverview(')),ctx);
const rows=[{date:'2026-12-01',amount:900,type:'out'},{date:'2026-12-03',amount:1500,type:'in'},{date:'2026-12-03',amount:100,type:'out'},{date:'2026-12-31',amount:100,type:'out'}];
test('detalhes diários e linha de zero entre débitos e créditos',()=>{
 const d=ctx.monthSeries('2026-12-03',rows);
 assert.equal(d[1].balance,-900);assert.equal(d[2].income,0);assert.equal(d[2].expense,0);assert.equal(d[2].balance,-900);
 assert.equal(d[3].income,1500);assert.equal(d[3].expense,100);assert.equal(d[3].balance,500);
 const {zero,points}=ctx.monthGeometry(d);assert.ok(points[1].y>zero&&points[3].y<zero);
});
test('datas distintas e pontos válidos do primeiro ao último dia',()=>{
 for(let n=1;n<=31;n++){
  const {ticks,points,zero}=ctx.monthGeometry(ctx.monthSeries('2026-12-'+String(n).padStart(2,'0'),[]));
  assert.equal(ticks.length,new Set(ticks).size);assert.equal(ticks.at(-1),n);
  assert.equal(points.at(-1).x,100);assert.ok(points.every(p=>p.y===zero&&Number.isFinite(p.y)));
 }
});
test('mouse e teclado exibem o dia, e ao sair volta para hoje',()=>{
 const nodes={},node=()=>({attrs:{},setAttribute(k,v){this.attrs[k]=v},getAttribute(k){return this.attrs[k]},style:{setProperty(){}},classList:{toggle(){}},append(){},replaceChildren(){},getBoundingClientRect(){return {left:5,width:300}},clientWidth:300,offsetWidth:190});
 ctx.$=id=>nodes[id]??=node();ctx.money=v=>String(v);ctx.document={createElement:node};
 ctx.drawCashMonth('2026-12-03',rows);
 const p=nodes.cashPlot;
 p.onpointermove({clientX:104});assert.equal(nodes.dayOut.textContent,'9');
 p.onkeydown({key:'ArrowRight',preventDefault(){}});assert.equal(nodes.dayStamp.textContent,'02/12');assert.equal(nodes.dayBalance.textContent,'-9');
 p.onpointerleave({pointerType:'mouse'});assert.equal(nodes.cashTip.hidden,true);assert.equal(p.attrs['aria-valuenow'],'3');
});
