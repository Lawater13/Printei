from pathlib import Path
root=Path(__file__).resolve().parents[1]
out=root/'android/app/src/main/assets'
out.mkdir(parents=True,exist_ok=True)
s=(root/'app/index.html').read_text()
# Preserve PC data schema and synchronization code; disable local Windows-only calls.
s=s.replace("https://raw.githubusercontent.com https://dktbbfboyclkzjsnqzfm.supabase.co", "https://raw.githubusercontent.com https://dktbbfboyclkzjsnqzfm.supabase.co")
extra="""<style>
@media(max-width:800px){html,body{min-width:0!important;width:100%!important;overflow-x:hidden}main{width:100%!important;max-width:100%!important;margin:0!important;padding:12px!important}header{position:relative!important;width:100%!important;padding:12px!important;display:block!important}header #nav{display:flex!important;overflow-x:auto!important;flex-wrap:nowrap!important;max-width:100%!important;width:100%!important;justify-content:flex-start!important}header #nav button{flex:0 0 auto!important;min-height:44px}header .brandrow{display:flex!important;flex-wrap:wrap!important}header .topstatus{display:flex!important;flex-wrap:wrap!important;max-width:100%!important}main section{max-width:100%!important;min-width:0!important}.grid{grid-template-columns:repeat(auto-fit,minmax(135px,1fr))!important}dialog{max-width:95vw!important;max-height:90vh!important;overflow:auto!important}input,select,textarea{font-size:16px!important}button{min-height:40px}#layoutToggle{display:none!important}}
</style><script>(()=>{const b=document.getElementById('updateCheck');const update=()=>PrinteiAndroid.check();b.onclick=update;document.getElementById('versionBadge').textContent='Android '+PrinteiAndroid.version();const gate=document.querySelector('#cloudGate .cg-card');if(gate){const n=document.createElement('button');n.type='button';n.textContent='↻ Atualizar Android';n.onclick=update;gate.append(n)}const note=document.createElement('p');note.className='muted';note.textContent='Android beta · registros sincronizados com o PC. Integrações locais da impressora, Bambu Studio, Drive e MakerWorld dependem do Windows nesta versão.';document.getElementById('home').prepend(note);const maker=document.getElementById('makerOpen');if(maker)maker.hidden=true;})();</script>"""
s=s.replace('</html>',extra+'</html>')
(out/'index.html').write_text(s)
for n in ('logo.svg','printer-cloud.js'):
 (out/n).write_bytes((root/'app'/n).read_bytes())
