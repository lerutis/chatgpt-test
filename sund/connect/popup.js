const $=s=>document.querySelector(s)
const scopes=chrome.runtime.getManifest().optional_host_permissions
const refresh=()=>chrome.runtime.sendMessage('refresh')
for(const [i,el] of [...document.querySelectorAll('input[type=checkbox]')].entries()){
 const permission={origins:[scopes[i]]}
 chrome.permissions.contains(permission).then(value=>el.checked=value)
 el.onchange=async()=>{
  try{
   if(el.checked)await chrome.permissions.request(permission)
   else await chrome.permissions.remove(permission)
  }finally{el.checked=await chrome.permissions.contains(permission);refresh()}
 }
}
$('form').onsubmit=async e=>{
 e.preventDefault()
 const secret=$('#code').value.trim()
 if(!/^[A-Za-z0-9_-]{43}$/.test(secret)){$('#error').textContent='Kopiera hela parkoden från Sund.';return}
 $('#error').textContent=''
 await chrome.storage.local.set({secret})
 $('#code').value=''
 refresh()
}
$('#clear').onclick=async()=>{await chrome.storage.local.remove('secret');refresh()}
async function update(){
 const {secret}=await chrome.storage.local.get('secret')
 $('#clear').hidden=!secret
 $('#state').textContent=secret?(await chrome.storage.session.get('status')).status||'Ansluter…':'Inte kopplad'
}
chrome.storage.onChanged.addListener(update)
update()
