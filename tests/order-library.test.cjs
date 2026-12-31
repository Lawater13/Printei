const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('node:fs').readFileSync(require('node:path').join(__dirname,'../app/index.html'),'utf8');
const part=(a,b)=>html.slice(html.indexOf(a),html.indexOf(b,html.indexOf(a)));
function setup(record){
 const nodes={};
 function node(){return {value:'',children:[],append(...items){this.children.push(...items)},prepend(){},replaceChildren(...items){this.children=items},addEventListener(){},dispatchEvent(){},close(){},focus(){},showModal(){},setAttribute(){}}}
 const ctx={document:{createElement:node},$:id=>nodes[id]??=node(),window:{},data:{projects:[{id:'a',name:'Tiara',hours:2},{id:'b',name:'Coração',hours:1}]},editingJob:record?.id,quoteOrderDraft:null,bedSourceRecord:()=>record,bedLocked:()=>false,bedBase:[{name:'A'},{name:'B'}],bedSource:'',projectTimeLabel:String,Event:class{},alert(){}};
 vm.runInNewContext(part('let autoName225','function initBeds()'),ctx);
 ctx.initLinks225();return ctx;
}
test('pesquisa por nome sem acento e arquivo',()=>{
 const c=setup();assert.ok(c.projectMatches225({name:'Coração',filename:'peca.3mf'},'coracao 3mf'));
});
test('novo pedido preenche apenas campos livres',()=>{
 const c=setup();c.$('jobName').value='Nome manual';c.$('jobClient').value='Ana';c.$('orderValue').value='45';
 c.chooseProject225(c.data.projects[0]);assert.equal(c.$('jobHours').value,'2.00');assert.equal(c.$('jobName').value,'Nome manual');
 assert.equal(c.$('jobClient').value,'Ana');assert.equal(c.$('orderValue').value,'45');
 assert.equal(c.window.orderProjectChanges225()[0],'a');
});
test('vínculo por item preservado na edição, troca e remoção',()=>{
 const record={id:'j',productionFileLinks:{0:'a',1:'b'}},c=setup(record);
 assert.equal(c.window.orderProjectChanges225(),null);
 c.$('jobProjects225').children[1].children.at(-1).onclick();
 const next=c.window.orderProjectChanges225();assert.equal(next[0],'a');assert.equal(next[1],'');assert.equal(record.productionFileLinks[1],'b');
 const reopened=setup({...record,productionFileLinks:next});
 assert.equal(reopened.$('jobProjects225').children[0].children.at(-1).textContent,'Desvincular');
 assert.equal(reopened.$('jobProjects225').children[1].children.at(-1).textContent,'Selecionar item');
 assert.ok(html.includes('if(fileLinks)j.productionFileLinks=fileLinks'));
});
test('pedido não responde a clique externo nem perde o vínculo se a impressão estiver monitorada',()=>{
 assert.ok(!html.includes("$('jobDialog').addEventListener('click'"));
 const c=setup();c.bedLocked=()=>true;c.chooseProject225(c.data.projects[0]);assert.equal(c.window.orderProjectChanges225(),null);
});
test('abre no formulário, pesquisa e salva projeto com tempo sem depender do formatador externo',()=>{
 const c=setup(),el=c.$;delete c.projectTimeLabel;
 el('jobDeadline').value='2027-01-05T09:00';
 el('jobProjects225').children[0].children.at(-1).onclick();
 assert.equal(el('projectDialog225').hidden,false);
 assert.equal(el('projectList225').children.length,2);
 el('projectQuery225').value='coracao';el('projectQuery225').oninput();
 el('projectList225').children[0].onclick();
 assert.equal(el('jobName').value,'Coração');assert.equal(el('jobDeadline').value,'2027-01-05T09:00');
 assert.equal(el('projectDialog225').hidden,true);assert.equal(c.window.orderProjectChanges225()[0],'b');
});
test('produtos com e sem projeto, preço sugerido e campos manuais',()=>{
 const c=setup(),el=c.$;
 c.data.products=[{id:'x',name:'Coroa',price:7,projectId:'a'},{id:'y',name:'Zebra',price:15}];
 el('pricing227').value='unit';el('jobClient').value='Ana';
 el('jobProjects225').children[0].children.at(-1).onclick();el('prod228').onclick();
 el('projectList225').children[0].onclick();
 assert.equal(el('price227').value,'7.00');assert.equal(el('jobName').value,'Coroa');
 assert.equal(c.window.orderProducts228()[0],'x');assert.equal(c.window.orderProjectChanges225()[0],'a');
 el('price227').value='9.00';el('jobProjects225').children[0].children.at(-2).onclick();el('projectList225').children[1].onclick();
 assert.equal(el('price227').value,'9.00');assert.equal(el('jobClient').value,'Ana');
 assert.equal(c.window.orderProducts228()[0],'y');assert.equal(c.window.orderProjectChanges225()[0],'');
 assert.equal(c.validLinks225(),true);
});
