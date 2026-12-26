const $=s=>document.querySelector(s),main=$('main'),dlg=$('dialog')
const esc=s=>String(s).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;')
const kr=n=>n.toLocaleString('sv-SE')+' kr'
const svg=d=>'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="'+d+'"/></svg>'
const logo='<a class="logo" href="/">'+svg('M3 9h18v12H3z M2 6h20v4H2z M12 6v15 M12 6C1 6 6 -4 12 6C18 -4 23 6 12 6')+'Forma</a>'
const arrow=svg('M4 12h16m-7-7 7 7-7 7')
let items=[],cart=JSON.parse(localStorage.formBag||'{}'),filter='Alla',timer,admin,area='Askar'
const by=id=>items.find(x=>x.id===id)
const selected=()=>items.filter(x=>cart[x.id]>0)
const total=()=>selected().reduce((n,x)=>n+x.price*cart[x.id],0)
const count=()=>selected().reduce((n,x)=>n+cart[x.id],0)
function note(t){const e=$('[role=status]');e.textContent=t;clearTimeout(timer);timer=setTimeout(()=>e.textContent='',3200)}
async function api(path,body){
const r=await fetch('/api/'+path,body?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:{})
const v=await r.json();if(!r.ok)throw Error(v.error);return v}
function art(x){
if(x.image)return '<div class="visual"><img src="'+esc(x.image)+'" alt="'+x.id+'"></div>'
const i=items.indexOf(x),g='g'+i+Math.random().toString(36).slice(2)
const [bg,top,l,r,ribbon,dark]=[['#f8e6d9','#ffb38b','#ec845c','#bc4b2f','#ffefbc','#dbad70'],['#ede9f7','#cfbdfa','#ac93e4','#7761b1','#6641a9','#38196e'],['#e3eddf','#b2cb95','#8dad73','#5b7953','#fff7cb','#d9bf85'],['#e0ebf6','#9ec8fa','#75a0df','#4765a6','#3059cd','#163581']][i]
return `<div class="visual"><svg viewBox="0 0 240 220" role="img" aria-label="Illustration av ${x.id}">
<defs><linearGradient id="${g}" x2=".8" y2="1"><stop stop-color="#fff" stop-opacity=".36"/><stop offset="1" stop-opacity=".045"/></linearGradient><linearGradient id="${g}b"><stop stop-color="${dark}"/><stop offset=".48" stop-color="${ribbon}"/><stop offset="1" stop-color="${dark}"/></linearGradient><filter id="${g}s" x="-60%" width="220%" y="-150%" height="400%"><feGaussianBlur stdDeviation="7"/></filter></defs>
<path fill="${bg}" d="M-50 -100H300V320H-50z"/><path fill="url(#${g})" d="M-50 -100H300V320H-50z"/>
<g transform="translate(120 113) scale(${i%2?'-':''}${i>1?1.02:.92} ${i%2?1.03:.91})">
<ellipse cx="9" cy="58" rx="74" ry="17" fill="${r}" opacity=".36" filter="url(#${g}s)"/>
<path fill="${l}" d="M-76 -16L8 9V76L-76 48Z"/><path fill="${r}" d="M8 9L76 -22V44L8 76Z"/>
<path fill="${dark}" d="M-43 -6l17 5v66l-17 -6zM36 -5l15 -7v68l-15 7z"/><path fill="${ribbon}" d="M-42 -6l15 5v65l-15 -5z"/>
<path d="M-76 -14L8 12L76 -20V-6L8 26L-76 0Z" opacity=".14"/>
<path fill="${l}" d="M-80 -25L8 2V20L-80 -8Z"/><path fill="${r}" d="M8 2L80 -30V-13L8 20Z"/>
<path fill="${top}" d="M-80 -25L-8 -54L80 -30L8 3Z"/>
<path fill="${ribbon}" d="M-46 -15L27 -45L44 -40L-28 -9V9L-46 3Z M-46 -39L-31 -45L53 -18L37 -10Z"/>
<path fill="${dark}" d="M37 -10L53 -18V0L37 7Z"/>
<path fill="url(#${g})" d="M-80 -25L-8 -54L80 -30V-13L76 -11V44L8 76L-76 48V-6L-80 -8Z"/>
<g transform="translate(0 -25)"><path d="M0 0Q-26 -7 -49 8L-35 9L-39 16Q-24 4 0 4M0 0Q21 -1 36 14L35 6L48 7Q28 -9 0 -3" fill="${ribbon}"/>
${[1,-1].map(s=>`<g transform="scale(${s} 1)"><path fill="${dark}" d="M0 0Q19 -38 37 -31C63 -20 36 6 0 0Z"/><path fill="url(#${g}b)" d="M0 -3Q22 -45 39 -33Q58 -25 35 -17Q24 -22 5 1Z"/><path fill="${ribbon}" d="M0 2Q40 -4 45 -24Q48 -1 6 5Z"/></g>`).join('')}
<rect x="-8" y="-10" width="17" height="15" rx="5" fill="url(#${g}b)"/></g></g></svg></div>`}
const tabs=(list,active,action)=>'<div class="tabs">'+list.map(t=>`<button data-act="${action}" data-id="${t}" class="${active===t?'on':''}" aria-pressed="${active===t}">${t}</button>`).join('')+'</div>'
function grid(list,action){
return '<section class="grid">'+list.map(x=>`<article><div class="thumb"><button class="metaPic" data-act="${action}" data-id="${x.id}" aria-label="Visa ${x.id}">${art(x)}</button><button class="add ${action==='detail'&&cart[x.id]?'active':''}" aria-label="${action==='detail'?'Lägg till':'Ändra'} ${x.id}" data-act="${action==='detail'?'add':'edit'}" data-id="${x.id}">${action==='detail'?cart[x.id]||'+':'✎'}</button></div><button class="meta" data-act="${action}" data-id="${x.id}"><div class="row"><h3>${x.id}</h3><b>${kr(x.price)}</b></div><p>${esc(x.description)}</p></button></article>`).join('')+'</section>'}
function shop(){
main.innerHTML=`<nav>${logo}<div class="row"><span class="tag">Testbutik</span><button class="circle" aria-label="Varukorg" data-act="bag">${svg('M4 7h16l1 14H3L4 7M8 9V6a4 4 0 0 1 8 0v3')}</button></div></nav>
<header><h1>Presentaskar</h1><p>Fyra tomma askar. Du väljer innehållet.</p></header>
${tabs(['Alla','R-serien','T-serien'],filter,'filter')}
${grid(items.filter(x=>filter==='Alla'||x.id[0]===filter[0]),'detail')}
<footer>Forma · SEK · <a href="/admin">Administration</a></footer>
${count()?`<button class="bar" data-act="bag"><i>${count()}</i><span>Visa varukorg</span>${kr(total())} ${arrow}</button>`:''}`}
function modal(title,body){
dlg.innerHTML=`<div class="row"><h2>${title}</h2><button class="circle" data-act="close" aria-label="Stäng">${svg('M6 6l12 12M6 18L18 6')}</button></div><div class="stack">${body}<p id="error" role="alert"></p></div>`
if(!dlg.open)dlg.showModal();dlg.scrollTop=0}
function change(id,delta){
cart[id]=Math.min(20,Math.max(0,(cart[id]||0)+delta));localStorage.formBag=JSON.stringify(cart);shop()}
function bag(){
modal('Din varukorg',count()?selected().map(x=>`<div class="line">${art(x)}<div><b>${x.id}</b><br><small>${kr(cart[x.id]*x.price)}</small></div><div class="qty"><button data-act="minus" data-id="${x.id}" aria-label="Minska ${x.id}">−</button>${cart[x.id]}<button data-act="plus" data-id="${x.id}" aria-label="Öka ${x.id}" ${cart[x.id]>=20?'disabled':''}>+</button></div></div>`).join('')+`<div class="row total">Summa<b>${kr(total())}</b></div><button class="primary" data-act="checkout">Till testkassan →</button><button class="secondary" data-act="close">Fortsätt handla</button>`:'<p>Här är det tomt än så länge.</p><button class="primary" data-act="close">Visa askar</button>')}
function checkout(){
modal('Testkassa',`<div class="notice">Simulering. Inga pengar dras och ingen leverans sker.</div><div>${selected().map(x=>`<div class="row">${cart[x.id]} × ${x.id}<b>${kr(cart[x.id]*x.price)}</b></div>`).join('')}</div>
<form id="demo" class="stack" data-key="${crypto.randomUUID().replaceAll('-','')}"><div class="options"><label><input name="method" type="radio" value="Kort" checked>Kort · Visa / Mastercard</label><label><input name="method" type="radio" value="Krypto">Krypto · USDC på Base</label></div><button class="primary">Simulera köp för ${kr(total())}</button></form><button data-act="bag">Tillbaka</button>`)}
async function dashboard(){
try{admin=await api('admin')}catch{
main.innerHTML=`<nav>${logo}<a href="/">Till butiken</a></nav><h1>Administration</h1><form id="login" class="stack"><label>Lösenord<input type="password" name="password" autocomplete="current-password" required></label><button class="primary">Logga in</button></form>`;return}
main.innerHTML=`<nav>${logo}<button data-act="logout">Logga ut</button></nav><h1>Administration</h1><p>Testläge · <a href="/">Öppna butiken ↗</a></p>${tabs(['Askar','Plånbok','Testköp'],area,'area')}`+
(area==='Askar'?grid(items,'edit'):area==='Plånbok'?`<form id="wallet" class="stack"><h3>USDC på Base</h3><div class="notice">Endast lokal testinställning. Adressen används inte för överföringar. Ange aldrig privata nycklar eller återställningsord.</div><label>Offentlig testadress<input name="address" autocomplete="off" maxlength="42" value="${esc(admin.wallet)}" placeholder="0x…" pattern="0x[a-fA-F0-9]{40}"></label><button class="primary">Spara testadress</button></form>`:
'<section class="stack">'+(admin.orders.map(o=>`<div class="panel"><div class="row"><b>#${o.id.slice(0,8)}</b><time>${new Date(o.time).toLocaleString('sv-SE')}</time></div><p>${o.lines.map(x=>x.qty+' × '+x.id).join(', ')}</p><div class="row">Simulerad · ${o.method}<b>${kr(o.total)}</b></div><small>Testadress · ${esc(o.destination||"Ej angiven")}</small></div>`).join('')||'<p>Inga testköp ännu.</p>')+'</section>')}
function edit(x){
modal('Ändra '+x.id,`<form class="stack" id="edit" data-id="${x.id}"><label>Pris i SEK<input type="number" inputmode="numeric" name="price" value="${x.price}" min="1" max="99999" required></label><label>Kort beskrivning<textarea name="description" rows="2" maxlength="180">${esc(x.description)}</textarea></label><label>Bild<input type="file" name="photo" accept="image/jpeg,image/png,image/webp"></label>${x.image?'<label class="row">Återställ illustration<input type="checkbox" name="resetPhoto"></label>':''}<button class="primary">Spara ändringar</button></form>`)}
async function photo(f){
if(!['image/jpeg','image/webp','image/png'].includes(f.type)||f.size>12000000)throw Error('Välj en JPG, PNG eller WebP under 12 MB.')
const pic=await createImageBitmap(f),c=document.createElement('canvas'),s=Math.min(1,960/Math.max(pic.width,pic.height));c.width=pic.width*s;c.height=pic.height*s
const ctx=c.getContext('2d');ctx.fillStyle='white';ctx.fillRect(0,0,c.width,c.height);ctx.drawImage(pic,0,0,c.width,c.height);pic.close();return c.toDataURL('image/jpeg',.84)}
document.addEventListener('click',async e=>{
const b=e.target.closest('[data-act]');if(!b)return
const {act,id}=b.dataset,x=by(id)
switch(act){
case 'filter':filter=id;shop();break
case 'area':area=id;await dashboard();break
case 'logout':await api('logout',{});await dashboard();break
case 'close':dlg.close();break
case 'edit':edit(x);break
case 'detail':modal(id,art(x)+`<p>Tom presentask · ${esc(x.description)}</p><button class="primary" data-act="add" data-id="${id}">Lägg till · ${kr(x.price)}</button>`);break
case 'bag':bag();break
case 'checkout':checkout();break
case 'add':dlg.close();if(cart[id]>=20)note('Högst 20 per modell');else change(id,1);break
case 'minus':case 'plus':change(id,act==='minus'?-1:1);bag()
}})
document.addEventListener('submit',async e=>{
e.preventDefault()
const f=e.target,v=Object.fromEntries(new FormData(f)),button=f.querySelector('button')
button.disabled=true
try{
if(f.id==='demo'){
const o=await api('demo',{key:f.dataset.key,method:v.method,total:total(),cart})
cart={};localStorage.removeItem('formBag');shop()
modal('Testköp klart',`<p>Referens #${o.id.slice(0,8)}. Ingen betalning eller leverans sker.</p><button class="primary" data-act="close">Tillbaka till butiken</button>`);return}
if(f.id==='edit'){
const x=by(f.dataset.id)
await api('item',{id:x.id,description:v.description.trim(),price:Number(v.price),image:v.photo.size?await photo(v.photo):v.resetPhoto?'':x.image})
items=await api('items');dlg.close()
}else await api(f.id,v)
await dashboard();if(f.id!=='login')note('Sparat')
}catch(e){if(dlg.open)$('#error').textContent=e.message;else note(e.message)}finally{button.disabled=false}
})
async function init(){items=await api('items');if(location.pathname==='/admin')await dashboard();else shop()}
init().catch(()=>note('Servern svarar inte. Försök igen.'))
