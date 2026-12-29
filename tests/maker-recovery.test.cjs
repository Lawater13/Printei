const {test}=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm');
const html=require('fs').readFileSync(require('path').join(__dirname,'../app/index.html'),'utf8');
const scripts=[...html.matchAll(/<script(?:\s[^>]*)?>(.*?)<\/script>/gs)].map(m=>m[1]);
const src=scripts.find(x=>x.includes('window.printeiMakerInitialized='));
function setup(){
 const nodes={},calls=[],timers=new Map();let seq=0;
 function node(){return {style:{},hidden:false,value:'',classList:{contains:()=>true,toggle(){},remove(){}},append(){},focus(){},getBoundingClientRect:()=>({left:0,top:100,width:900,height:696,right:900,bottom:796}),getClientRects:()=>[{}]}}
 const e=id=>nodes[id]??=node();
 const ctx={document:{getElementById:e,documentElement:node(),querySelector:()=>null,querySelectorAll:()=>[],addEventListener(){},createElement:node},innerWidth:900,innerHeight:800,addEventListener(){},setInterval(){},setTimeout(f){timers.set(++seq,f);return seq},clearTimeout(i){timers.delete(i)},makerPaneLayout:async()=>{},makerPaneAction:async(...a)=>calls.push(a),fetch:async(path,opt)=>{calls.push([path,JSON.parse(opt.body).query]);return {ok:true,json:async()=>({ok:true})}},AbortController,URL};
 ctx.window=ctx;vm.runInNewContext(src,ctx);
 e('makerExploreQuery').value='A1 mini';
 return {ctx,e,calls,timers,tick:async()=>{const [id,fun]=timers.entries().next().value;timers.delete(id);await fun()},search:()=>e('makerExploreSearch').onsubmit({preventDefault(){}})};
}
test('MakerWorld repete a consulta uma vez e libera importação por link',async()=>{
 const {ctx,e,calls,tick,timers}=setup();
 await ctx.printeiMakerInitialized();await tick();await tick();
 assert.deepEqual(calls,[['search','A1 mini']]);assert.equal(e('makerNativeSurface').hidden,true);assert.equal(timers.size,0);
 await e('makerWindow').onclick();assert.deepEqual(calls[1],['/makerworld/explore','A1 mini']);
 ctx.printeiMakerLoaded(true);assert.equal(e('makerNativeSurface').hidden,true);
 await e('makerRetry').onclick();assert.equal(e('makerNativeSurface').hidden,false);
 ctx.printeiMakerLoaded(true);assert.equal(timers.size,0);
});
test('MakerWorld processa pesquisa pendente e cancela nova tentativa após carregar',async()=>{
 const {ctx,search,calls,timers,e}=setup();search();await new Promise(r=>setImmediate(r));await ctx.printeiMakerInitialized();
 assert.deepEqual(calls,[['search','A1 mini']]);ctx.printeiMakerLoaded(true);assert.equal(timers.size,0);assert.equal(e('makerExploreStatus').textContent,'');
});
test('Falha de inicialização oferece nova tentativa sem travar a tela',async()=>{
 const {search,tick,e}=setup();search();await tick();assert.equal(e('makerRetry').hidden,false);assert.equal(e('makerNativeSurface').hidden,true);
});
