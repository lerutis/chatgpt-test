const assert = require('node:assert/strict')
const fs=require('node:fs')
const api = new Function(fs.readFileSync(__dirname+'/connect/sources.js','utf8')+';return {siteRequest,parseRows}')()
const {parseRows,siteRequest}=api
for(const site of [-1,-2,-3]){
 const rows=[{id:14,t:14,fid:14,name:'Skärgård.2026',filename:'a.torrent',seeders:4}]
 const result=parseRows(site,site===-2?{torrentList:rows}:rows)
 assert.equal(result.Rows[0].Number,'14')
 assert.equal(result.Rows[0].Title,rows[0].name)
 assert.equal(parseRows(site,{}).Code,'format')
}
async function test(){
 let count=0
 global.fetch=async (url,options)=>{
  count++
  assert.equal(options.redirect,'error')
  assert.equal(options.credentials,'include')
  return new Response('d4:infodee')
 }
 assert.equal((await siteRequest('https://superbits.org',-1,'get','/api/v1/torrents/download/14')).Code,'ok')
 assert.equal((await siteRequest('https://superbits.org',-1,'get','https://other.invalid')).Code,'origin')
 assert.equal((await siteRequest('https://www.torrentleech.org',-2,'get','/download/1/..')).Code,'origin')
 assert.equal(count,1)
 global.fetch=async()=>new Response('login',{status:403})
 assert.equal((await siteRequest('https://www.torrentday.com',-3,'query','/t.json?1;q=test')).Code,'auth')
 console.log('Connect fixtures OK')
}
test().catch(error=>{console.error(error);process.exitCode=1})
