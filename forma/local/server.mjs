import http from 'node:http'
import {DatabaseSync} from 'node:sqlite'
import {randomBytes,timingSafeEqual} from 'node:crypto'
import {readFileSync} from 'node:fs'
process.chdir(import.meta.dirname)
process.umask(0o077)
const db=new DatabaseSync('form.sqlite')
db.exec('CREATE TABLE IF NOT EXISTS kv(k TEXT PRIMARY KEY, v TEXT NOT NULL); CREATE TABLE IF NOT EXISTS orders(id TEXT PRIMARY KEY, data TEXT NOT NULL)')
const get=k=>JSON.parse(db.prepare('SELECT v FROM kv WHERE k=?').get(k)?.v??'null')
const put=(k,v)=>db.prepare('INSERT OR REPLACE INTO kv VALUES (?,?)').run(k,JSON.stringify(v))
const codes=['R30','T30','R60','T60']
if(!get('items'))put('items',codes.map((id,i)=>({id,price:[89,99,129,149][i],description:['Aprikos','Lavendel','Salvia','Himmelsblå'][i],image:''})))
const token=()=>randomBytes(24).toString('hex')
const password=process.env.FORM_PASSWORD||token().slice(0,16)
if(password.length<12)throw Error('Använd minst 12 tecken')
const port=Number(process.env.PORT||3080), origin='http://127.0.0.1:'+port
const sessions=new Map(), failures=[]
function check(ok,message='Ogiltiga uppgifter',status=400){if(!ok)throw {message,status}}
const app=http.createServer(async(req,res)=>{
res.setHeader('Cache-Control','no-store')
res.setHeader('Content-Security-Policy',"default-src 'self'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
res.setHeader('X-Content-Type-Options','nosniff')
const json=data=>{res.setHeader('Content-Type','application/json');res.end(JSON.stringify(data))}
try{
check(req.headers.host==='127.0.0.1:'+port,'Använd '+origin,403)
const url=req.url,post=req.method==='POST'
check(post||req.method==='GET')
const sid=req.headers.cookie?.match(/(?:^|; )form=([a-f0-9]+)/)?.[1]
const admin=sessions.get(sid)>Date.now()
if(!post){
const file={'/':'index.html','/admin':'index.html','/style.css':'style.css','/app.js':'app.js'}[url]
if(typeof file==='string'){
res.setHeader('Content-Type',({'css':'text/css','html':'text/html','js':'text/javascript'})[file.split('.')[1]]+'; charset=utf-8')
return res.end(readFileSync('public/'+file))}
if(url==='/api/items')return json(get('items'))
if(url==='/api/admin'){
check(admin,'Logga in',401)
return json({wallet:get('wallet')||'',orders:db.prepare('SELECT data FROM orders ORDER BY rowid DESC LIMIT 100').all().map(row=>JSON.parse(row.data))})}
check(false,'Saknas',404)}
check(req.headers.origin===origin&&req.headers['content-type']==='application/json','Nekad',403)
let bytes=0,chunks=[]
for await(const c of req){bytes+=c.length;check(bytes<=1200000,'För stor fil');chunks.push(c)}
const b=JSON.parse(Buffer.concat(chunks).toString())
if(url==='/api/login'){
while(failures[0]<Date.now()-60000)failures.shift()
check(failures.length<8,'För många försök. Vänta en minut.',429)
failures.push(Date.now())
const a=Buffer.from(String(b.password)),p=Buffer.from(password)
check(a.length===p.length&&timingSafeEqual(a,p),'Fel lösenord',401)
failures.pop()
const key=token()
sessions.set(key,Date.now()+3600000)
res.setHeader('Set-Cookie','form='+key+'; HttpOnly; SameSite=Strict; Path=/; Max-Age=3600')
return json({ok:true})}
const items=get('items')
if(url==='/api/demo'){
check(['Kort','Krypto'].includes(b.method))
const lines=items.map(({id,price})=>{
const qty=b.cart[id]??0
check(Number.isInteger(qty)&&qty>=0&&qty<=20)
return {id,price,qty}}).filter(x=>x.qty)
const total=lines.reduce((n,x)=>n+x.price*x.qty,0)
check(total>0&&total===b.total,'Priset har ändrats. Ladda om sidan.')
check(/^[0-9a-f]{32}$/.test(b.key))
const order={destination:get('wallet')||'',id:b.key,time:new Date().toISOString(),method:b.method,lines,total,status:'Simulerad'}
db.prepare('INSERT OR IGNORE INTO orders VALUES (?,?)').run(b.key,JSON.stringify(order))
return json({id:b.key})}
check(admin,'Logga in igen',401)
if(url==='/api/logout')sessions.delete(sid)
else if(url==='/api/wallet'){
check(b.address===''||(/^0x[0-9A-Fa-f]{40}$/.test(b.address)&&!/^0x0{40}$/.test(b.address)),'Ange en offentlig testadress på Base med 0x och 40 hextecken.')
put('wallet',b.address)}
else if(url==='/api/item'){
const i=codes.indexOf(b.id)
check(i>=0&&Number.isSafeInteger(b.price)&&b.price>=1&&b.price<=99999&&typeof b.description==='string'&&b.description.length<=180)
check(b.image===''||(/^data:image\/jpeg;base64,\/9j\/[a-zA-Z0-9+/=]+$/.test(b.image)&&b.image.length<1100000),'Välj en mindre bild')
items[i]={id:b.id,price:b.price,description:b.description,image:b.image}
put('items',items)}
else check(false,'Saknas',404)
json({ok:true})
}catch(e){res.statusCode=e.status||400;json({error:e.status?e.message:'Kontrollera uppgifterna'})}})
app.listen(port,'127.0.0.1',()=>console.log('Butik '+origin+'\nAdmin '+origin+'/admin'+(process.env.FORM_PASSWORD?'':'\nTillfälligt lösenord '+password)))
