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

# Use bundled logo and native PDF export only on Android.
old="const logo=new Image();logo.src='/icon-512.png';await logo.decode();"
assert s.count(old)==1, 'PDF logo source changed'
s=s.replace(old,"const logo=new Image();logo.src='/logo.svg';await logo.decode();")
old="dl(pdfPages(pages),quotePdfFilename(s.rows,client,date));$('quoteDialog').close()"
if old not in s:
 old="dl(pdf.blob,pdf.name);$('quoteDialog').close()"
 assert s.count(old)==1, 'PDF export source changed'
 s=s.replace(old,"await androidExportQuote(pdf.blob,pdf.name,e.submitter?.id==='quoteSavePdf');$('quoteDialog').close()")
else:
 s=s.replace(old,"await androidExportQuote(pdfPages(pages),quotePdfFilename(s.rows,client,date),e.submitter?.id==='quoteSavePdf');$('quoteDialog').close()")
s=s.replace('id="quoteGenerate" type="submit">Baixar PDF</button>', 'id="quoteGenerate" type="submit">Enviar PDF pelo WhatsApp</button><button id="quoteSavePdf" type="submit" class="secondary">Salvar PDF</button>')


# Render the original vector logo as separate transparent splash layers.
# Preserve the existing rotation and ring-reveal animations.
import re
from xml.etree import ElementTree as ET
ET.register_namespace('', 'http://www.w3.org/2000/svg')
logo=ET.fromstring((root/'app/logo.svg').read_text())
parts=list(logo)
assert len(parts)==6 and parts[2].tag.endswith('circle'), 'Original logo structure changed'
for name,indices in [('symbol',(1,3,4,5)),('ring',(2,))]:
 layer=ET.Element(logo.tag,logo.attrib)
 for i in indices: layer.append(parts[i])
 svg=ET.tostring(layer,encoding='unicode')
 from urllib.parse import quote
 uri='data:image/svg+xml,'+quote(svg,safe='')
 pattern=r'(<img class="startup-'+name+r'"[^>]*src=")[^"]+(")'
 s,n=re.subn(pattern,lambda m:m[1]+uri+m[2],s)
 assert n==1, 'Splash layer not found: '+name


# Attach receipts only to real incoming sales; reuse synchronized cash records.
old="line.append(actions);hist.append(card)"
assert s.count(old)==1, 'Cash history structure changed'
s=s.replace(old,"if(x.type==='in'&&x.category==='Venda')actions.append(button('Emitir recibo',()=>window.androidReceipt(x.id)));line.append(actions);hist.append(card)")

extra='<style>'+ (root/'android/mobile.css').read_text() +'\n'+(root/'android/tech.css').read_text() +'</style><script>'+ (root/'android/mobile.js').read_text() +'\n'+(root/'android/tech.js').read_text() +'</script>'
s=s.replace('</html>',extra+'</html>')
(out/'index.html').write_text(s)
for n in ('logo.svg','printer-cloud.js'):
 (out/n).write_bytes((root/'app'/n).read_bytes())
