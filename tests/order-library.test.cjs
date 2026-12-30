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
 assert.equal(reopened.$('jobProjects225').children[1].children.at(-1).textContent,'Selecionar projeto');
 assert.ok(html.includes('if(fileLinks)j.productionFileLinks=fileLinks'));
});
test('pedido não responde a clique externo nem perde o vínculo se a impressão estiver monitorada',()=>{
 assert.ok(!html.includes("$('jobDialog').addEventListener('click'"));
 const c=setup();c.bedLocked=()=>true;c.chooseProject225(c.data.projects[0]);assert.equal(c.window.orderProjectChanges225(),null);
});
