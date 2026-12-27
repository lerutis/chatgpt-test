package main

// Executed only in the site's own top-level profile. Forward only release
// metadata or the selected torrent file. Never read credentials or cookies.
const siteFetch = `async function(origin,path,site,ref,download){
 if(window!==window.top||location.origin!==origin)return
 const send=(Code,v={})=>chrome.webview.postMessage(JSON.stringify({Ref:ref,Code,...v}))
 try{
 const u=new URL(path,origin)
 if(u.origin!==origin)return send('origin')
 const res=await fetch(u,{mode:'same-origin',credentials:'same-origin',redirect:'error',cache:'no-store',signal:AbortSignal.timeout(13500)})
 if(!res.ok)return send([401,403].includes(res.status)?'auth':'http')
 if((res.headers.get('content-type')||'').includes('text/html'))return send('auth')
 if(download){
 const data=new Uint8Array(await res.arrayBuffer())
 if(data.length>12582912||data[0]!==100)return send('format')
 let raw=''
 for(let i=0;i<data.length;i+=16384)raw+=String.fromCharCode(...data.subarray(i,i+16384))
 return send('ok',{Data:btoa(raw)})
 }
 const json=await res.json()
 const list=site===-2?json?.torrentList:json
 if(!Array.isArray(list))return send('format')
 const cats={
 '-1':[[1,4,5,6,7,24,21,25],[2,8,18,26,27,28]],
 '-2':[[8,9,11,37,43,14,12,13,47,15,29,36],[26,32,27,34,35,44]],
 '-3':[[25,96,11,5,103,3,21,22,13,44,48,1],[24,104,32,31,33,46,82,14,26,7,34,2,29,30,95]]
 }[site]
 const Rows=[]
 for(const x of list.slice(0,200)){
 if(!x||!x.name)continue
 const cat=Number(x.categoryID??x.category??x.c)
 const Kind=cats[1].includes(cat)?'TV':cats[0].includes(cat)?'Film':''
 if(!Kind&&cat>0)continue
 const DateText=x.ctime?new Date(Number(x.ctime)*1000).toISOString():String(x.addedTimestamp||x.added||'')
 Rows.push({Kind,Number:String(site===-1?x.id:site===-2?x.fid:x.t),Title:String(x.name).slice(0,600),File:site===-2?String(x.filename||''):'',Date:DateText.slice(0,10),Size:Math.trunc(Number(x.size)||0),Seeders:Math.trunc(Number(x.seeders)||0),Free:site===-1?Number(x.frileech)===1:String(x.download_multiplier??x['download-multiplier'])==='0'})
 }
 send('ok',{Rows})
 }catch(e){send(e.name==='TimeoutError'?'timeout':e.name==='SyntaxError'?'format':'auth')}
}`
