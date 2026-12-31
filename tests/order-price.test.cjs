const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const s=require('node:fs').readFileSync('app/index.html','utf8');
function setup(qty,total,old={},quote=null){
 const nodes={},$=id=>nodes[id]??={value:'',addEventListener(k,fn){this[k]=fn},setCustomValidity(msg){this.msg=msg},get validity(){return {valid:!this.msg&&this.value!==''&&Number(this.value)>=0}},focus(){},select(){}};
 $('orderQty').value=qty;$('orderValue').value=total;
 const ctx={$,data:{jobs:old?[{id:1,...old}]:[]},editingJob:old?1:null,quoteOrderDraft:quote,money:v=>v.toFixed(2)};
 vm.runInNewContext(s.slice(s.indexOf('function priceUpdate227'),s.indexOf('const jobDialog=$("jobDialog");')),ctx);
 ctx.priceInit227();
 return {$,change:(id,v)=>{$(id).value=v;$(id).input()},toggle:()=>$('switch227').onclick()};
}
test('Pedido novo: duas tiaras a sete e alteração para três',()=>{
 const {$,change}=setup(1,0,null);
 change('orderQty',2);change('price227','7');
 assert.equal($('orderValue').value,'14.00');assert.equal($('summary227').textContent,'2 × 7.00 = 14.00');
 change('orderQty',3);assert.equal($('orderValue').value,'21.00');
 change('price227','0.29');assert.equal($('orderValue').value,'0.87');
});
test('Reabre e soma uma unidade no Caixa sem multiplicar duas vezes',()=>{
 const {$,change,toggle}=setup(2,14);
 assert.equal($('price227').value,'7.00');
 $('orderValue').value='21.00';change('orderQty',3);
 assert.equal($('orderValue').value,'21.00');
 toggle();change('orderQty',7);assert.equal($('orderValue').value,'21.00');
 toggle();assert.equal($('price227').value,'3.00');
});
test('Preserva centavos, orçamentos e escolha explícita de preço fechado',()=>{
 for(const args of [[3,10],[2,14,{pricing227:'total'}],[2,14,null,{items:[{},{}]}],[2,14,{quoteDetails:{items:[{}]}}]]){
  const {$,change}=setup(...args);
  assert.equal($('pricing227').value,'total');change('orderQty',5);
  assert.equal($('orderValue').value,args[1].toFixed(2));
 }
 const {$,toggle}=setup(3,10);toggle();assert.equal($('price227').value,'');toggle();assert.equal($('price227').value,'10.00');
});
