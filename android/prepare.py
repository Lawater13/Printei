from pathlib import Path
root=Path(__file__).resolve().parents[1]
out=root/'android/app/src/main/assets'
out.mkdir(parents=True,exist_ok=True)
s=(root/'app/index.html').read_text()
# Disable desktop premium workspace class in the mobile build only.
s=s.replace('classList.add("premium-layout")', 'classList.remove("premium-layout")').replace("classList.add('premium-layout')", "classList.remove('premium-layout')")
# Do not apply desktop layout settings or alter their synchronized values.
s=s.replace("const printeiStorage={getItem:k=>localStorage.getItem(printeiPrefix+k)", "const printeiStorage={getItem:k=>k.startsWith('printei-layout-')||k==='printei-home-layout-v1'?null:localStorage.getItem(printeiPrefix+k)")
s=s.replace("setItem:(k,v)=>{const old=localStorage.getItem(printeiPrefix+k);", "setItem:(k,v)=>{if(k.startsWith('printei-layout-')||k==='printei-home-layout-v1')return;const old=localStorage.getItem(printeiPrefix+k);")
s=s.replace("removeItem:k=>{const old=localStorage.getItem(printeiPrefix+k);", "removeItem:k=>{if(k.startsWith('printei-layout-')||k==='printei-home-layout-v1')return;const old=localStorage.getItem(printeiPrefix+k);")
extra='<style>'+ (root/'android/mobile.css').read_text() +'\n'+(root/'android/tech.css').read_text() +'</style><script>'+ (root/'android/mobile.js').read_text() +'\n'+(root/'android/tech.js').read_text() +'</script>'
s=s.replace('</html>',extra+'</html>')
(out/'index.html').write_text(s)
for n in ('logo.svg','printer-cloud.js'):
 (out/n).write_bytes((root/'app'/n).read_bytes())
