const {test}=require('node:test'), assert=require('node:assert/strict'), vm=require('node:vm');
const html=require('node:fs').readFileSync(process.env.HUB_PREVIEW||require('node:path').join(__dirname,'../app/index.html'),'utf8');
test('Acesso a telas, vendas, prazos e cadastros pela busca',()=>{
 const nodes={},calls=[];
 function element(){return {children:[],click(){this.onclick()},append(b){this.children.push(b)},replaceChildren(){this.children=[]},querySelector(){return this.children[0]},setAttribute(){},focus(){},scrollIntoView(){},showModal(){},close(){},getClientRects(){return [1]}}}
 const $=id=>nodes[id]??=element();
 const document={createElement:element,querySelector:k=>k.includes('caption')?{replaceWith:b=>nodes.hubFind=b}:null,addEventListener(k,fn){this[k]=fn}};
 const tabs=vm.runInNewContext('('+html.match(/const tabs=(\{home:[^}]*\})/)[1]+')');
 const ctx={document,$,tabs,requestAnimationFrame:f=>f(),tab:id=>calls.push(id),newOrder:()=>calls.push('pedido'),openClient:()=>calls.push('cliente'),window:{openQuickSale:()=>calls.push('venda'),printeiEditProduct216:()=>calls.push('produto')}};
 vm.runInNewContext(html.match(/<script id="hubShortcuts">([\s\S]*?)<\/script>/)[1],ctx);
 document.keydown({ctrlKey:true,key:'k',preventDefault(){}});
 assert.equal(nodes.hubResults.children.length,Object.keys(tabs).length+8);
 for(const [q,dest] of [['venda','venda'],['pedido','pedido'],['prazo','printerProduction'],['cadastrar cliente','cliente'],['cadastrar produto','produto'],['orcamento','calc'],['dizimo','home'],['bambu','home'],['projetos','projects']]){
  nodes.hubQuery.value=q;nodes.hubQuery.oninput();nodes.hubQuery.onkeydown({key:'Enter',preventDefault(){}});
  assert.equal(calls.pop(),dest);
 }
 assert.equal(nodes.plannerDemandPanel.open,true);
});
