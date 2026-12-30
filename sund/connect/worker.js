importScripts('sources.js')
const scopes=chrome.runtime.getManifest().optional_host_permissions
const status=value=>chrome.storage.session.set({status:value})
const bytes=s=>new TextEncoder().encode(s)
const encode=b=>btoa(String.fromCharCode(...new Uint8Array(b))).replaceAll('+','-').replaceAll('/','_').replaceAll('=','')
async function proof(secret,message){
 const key=await crypto.subtle.importKey('raw',bytes(secret),{name:'HMAC',hash:'SHA-256'},false,['sign'])
 return encode(await crypto.subtle.sign('HMAC',key,bytes(message)))
}
let socket,generation=0
async function start(reset=false){
 if(!reset&&socket&&socket.readyState<2)return
 const turn=++generation
 socket?.close()
 const {secret}=await chrome.storage.local.get('secret')
 const granted=await chrome.permissions.getAll()
 const IDs=scopes.flatMap((s,i)=>granted.origins.includes(s)?[-1-i]:[])
 if(turn!==generation||!secret)return
 status('Ansluter till Sund…')
 const ws=socket=new WebSocket('ws://127.0.0.1:9284/connect')
 let expected,ready=false,denied=false,heartbeat
 const timer=setTimeout(()=>ws.close(),9000)
 ws.onclose=()=>{
  clearTimeout(timer);clearInterval(heartbeat)
  if(turn===generation&&!denied)status('Sund är offline · försöker igen')
 }
 ws.onmessage=async e=>{
  if(turn!==generation)return
  try{
   const msg=JSON.parse(e.data)
   if(!ready){
    if(!expected&&msg.Challenge){
     const Nonce=encode(crypto.getRandomValues(new Uint8Array(32)))
     const challenge=msg.Challenge+'.'+Nonce+'.'+JSON.stringify(IDs)
     expected=await proof(secret,'server.'+challenge)
     ws.send(JSON.stringify({Nonce,IDs,Proof:await proof(secret,'client.'+challenge)}))
     return
    }
    if(!expected||msg.Proof!==expected){
     denied=true;status('Ogiltig parkod · koppla igen');ws.close();return
    }
    ready=true
    clearTimeout(timer)
    heartbeat=setInterval(()=>{if(ws.readyState===1)ws.send('{}')},20000)
    status('Ansluten · '+IDs.length+' valda sajter')
    return
   }
   const {ID,Ref,Action,Path}=msg
   const scope=scopes[-1-ID]
   if(!IDs.includes(ID)||!await chrome.permissions.contains({origins:[scope]}))return
   const origin=new URL(scope).origin
   let result
   if(Action==='open'){
    await chrome.tabs.create({url:origin+'/'})
    result={Code:'open'}
   }else result=await siteRequest(origin,ID,Action,Path)
   if(ws.readyState===1)ws.send(JSON.stringify({...result,Ref}))
  }catch{ws.close()}
 }
}
chrome.runtime.onMessage.addListener((m,_,respond)=>{if(m==='refresh'){start(true);respond(true)}})
chrome.permissions.onRemoved.addListener(()=>start(true))
chrome.alarms.onAlarm.addListener(()=>start())
chrome.runtime.onStartup.addListener(()=>start())
chrome.runtime.onInstalled.addListener(()=>start())
chrome.alarms.create('sund',{periodInMinutes:1})
start()
