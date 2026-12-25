const assert=require("node:assert/strict")
const page=require("fs").readFileSync("index.html","utf8").split("<script>")[1].split("</script>")[0]
const elements={}
global.document={getElementById(id){return elements[id]??={checked:false,value:'',options:[],replaceChildren(...args){this.options=args;this.value=args[0]?.value??''},addEventListener(){},insertAdjacentHTML(){}}}}
global.Option=class{constructor(t,v){this.value=v}}
global.setInterval=()=>{}
let p={IP:"192.168.10.8",ISO:"test.iso",Index:1,Apps:["7zip.7zip"],Offline:true,Patches:[],ThisPC:false,Hidden:false,Compact:false,FullPath:false,NoSearch:false,NoWidgets:false,NoAds:false,NoTips:false,NoGameCapture:false,Dark:false,Extensions:true,Left:false,Updates:false,BootEx:true}
let state={profile:p,ips:[p.IP],isos:[p.ISO],folder:'test',busy:false,ready:false}
global.fetch=async()=>({json:async()=>state})
eval(page+`
;(async()=>{
await refresh()
assert.deepEqual(profile(),p)
assert.equal($('start').disabled,true)
state.busy=true;state.elapsed=17;state.events=['>> Preflight','>> Step 2']
await refresh()
assert.equal($('setup').disabled,true);assert.match($('status').textContent,/17 s/);assert.match($('events').textContent,/Step 2/)
state.busy=false;state.jobError='bad index'
await refresh();assert.match($('error').textContent,/bad index/)
state.jobError='';state.ready=true;state.saved=p
await refresh();assert.equal($('start').disabled,false)
$('Dark').checked=true;update();assert.equal($('start').disabled,true)
$('Dark').checked=false;$('Offline').checked=false;update()
assert.equal($('start').disabled,true)
$('Offline').checked=true;$('NoTips').checked=true;update()
assert.equal(profile().NoTips,true);assert.equal($('start').disabled,true)
$('NoTips').checked=false;available=['01.msu','02.msu'];chosen.add('02.msu');update()
assert.deepEqual(profile().Patches,['02.msu']);assert.equal($('start').disabled,true)
console.log("PASS UI state transitions, offline, preferences, MSU")
})()`)
