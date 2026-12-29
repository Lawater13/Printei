const {test}=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const h=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
test('Visão geral mantém impressora, dízimo e indicadores sem painel compacto',()=>{
 const home=h.match(/<section id="home">[\s\S]*?<\/section>/)[0];
 for(const id of ['homeTitheCard','printerOverview','homeKpiStrip','upcoming'])assert.ok(home.includes('id="'+id+'"'));
 assert.ok(!h.includes('home-compact216'));
});
test('Pedidos e Vendas têm registros separados sem mudar os dados do Caixa',()=>{
 const data={jobs:[{id:'p',status:'Pendente'},{id:'v',externalSale:true,status:'Concluído'}],cash:[{orderId:'v',amount:3000}]};
 const initial=JSON.stringify(data);
 const orders=h.match(/function renderOrders\(\)\{const orders=(.*?),active=/)[1];
 const sales=h.match(/const rows=(data.jobs.filter\(j=>j.externalSale\))\.filter/)[1];
 assert.deepEqual(vm.runInNewContext(orders,{data}).map(x=>x.id),['p']);
 assert.deepEqual(vm.runInNewContext(sales,{data}).map(x=>x.id),['v']);
 assert.equal(JSON.stringify(data),initial);
 for(const id of ['sales','orders','products','projects'])assert.equal(h.split('<section id="'+id+'">').length,2)
});
