async function siteRequest(origin,site,action,path){
 const download=action==='get'
 const paths=download?[
  /^\/api\/v1\/torrents\/download\/[1-9]\d{0,17}$/,
  /^\/download\/[1-9]\d{0,17}\/[^/?#\\]+$/,
  /^\/download\.php\/([1-9]\d{0,17})\/\1\.torrent$/
 ]:[
  /^\/api\/v1\/torrents\?[^#]+$/,
  /^\/torrents\/browse\/list\/exact\/1\/query\/[^/]+\/orderby\/added\/order\/desc$/,
  /^\/t\.json\?[\d;]+q=[^#]+$/
 ]
 if(!['get','query'].includes(action)||!paths[-1-site]?.test(path))return {Code:'origin'}
 try{
  const u=new URL(path,origin)
  if(u.origin!==origin||u.pathname!==path.split('?')[0])return {Code:'origin'}
  const signal=AbortSignal.timeout(13500)
  const request=url=>fetch(url,{credentials:'include',redirect:'error',cache:'no-store',signal})
  let res=await request(u)
  if(!res.ok)return {Code:[401,403].includes(res.status)?'auth':'http'}
  if((res.headers.get('content-type')||'').includes('text/html'))return {Code:'auth'}
  const max=download?12582912:8388608
  if(Number(res.headers.get('content-length'))>max)return {Code:'format'}
  const reader=res.body.getReader(), chunks=[]
  let total=0
  for(;;){
   const {value,done}=await reader.read()
   if(done)break
   total+=value.length
   if(total>max){await reader.cancel();return {Code:'format'}}
   chunks.push(value)
  }
  const bytes=new Uint8Array(await new Blob(chunks).arrayBuffer())
  if(download){
   if(bytes[0]!==100)return {Code:'format'}
   let raw=''
   for(let i=0;i<bytes.length;i+=16384)raw+=String.fromCharCode(...bytes.subarray(i,i+16384))
   return {Code:'ok',Data:btoa(raw)}
  }
  return parseRows(site,JSON.parse(new TextDecoder().decode(bytes)))
 }catch(e){return {Code:e.name==='TimeoutError'?'timeout':e.name==='SyntaxError'?'format':'auth'}}
}
function parseRows(site,json){
 const list=site===-2?json?.torrentList:json
 if(!Array.isArray(list))return {Code:'format'}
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
 const DateText=Number.isFinite(Number(x.ctime))&&x.ctime?new Date(Number(x.ctime)*1000).toISOString():String(x.addedTimestamp||x.added||'')
 Rows.push({Kind,Number:String(site===-1?x.id:site===-2?x.fid:x.t),Title:String(x.name).slice(0,600),File:site===-2?String(x.filename||''):'',Date:DateText.slice(0,10),Size:Math.trunc(Number(x.size)||0),Seeders:Math.trunc(Number(x.seeders)||0),Free:site===-1?Number(x.frileech)===1:String(x.download_multiplier??x['download-multiplier'])==='0'})
 }
 return {Code:'ok',Rows}
}
