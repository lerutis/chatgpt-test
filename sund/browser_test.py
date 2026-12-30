import os,asyncio,json,base64,hmac,secrets,tempfile
from playwright.async_api import async_playwright
from websockets.asyncio.server import serve
secret=secrets.token_urlsafe(32)
def proof(message):return base64.urlsafe_b64encode(hmac.digest(secret.encode(),message.encode(),'sha256')).decode().rstrip('=')
async def run():
 q=asyncio.Queue()
 async def server(ws):
  assert ws.request.headers['Origin'].startswith('chrome-extension://')
  nonce=secrets.token_urlsafe(32)
  await ws.send(json.dumps(dict(Challenge=nonce)))
  d=json.loads(await ws.recv())
  challenge=nonce+'.'+d['Nonce']+'.'+json.dumps(d['IDs'],separators=(',',':'))
  assert proof('client.'+challenge)==d['Proof']
  await ws.send(json.dumps(dict(Proof=proof('server.'+challenge))))
  await q.put((ws,d['IDs']))
  await ws.wait_closed()
 async with serve(server,'127.0.0.1',9284),async_playwright() as pw:
  root=os.path.abspath('connect')
  with tempfile.TemporaryDirectory() as tmp:
   ctx=await pw.chromium.launch_persistent_context(tmp,channel='chromium',headless=True,args=['--disable-extensions-except='+root,'--load-extension='+root])
   sw=ctx.service_workers[0] if ctx.service_workers else await ctx.wait_for_event("serviceworker",timeout=5000)
   page=await ctx.new_page()
   page.on('pageerror',lambda e: print(e))
   await page.goto(sw.url.replace('worker.js','popup.html'))
   await page.fill('#code',secret)
   await page.click('form button')
   ws,ids=await asyncio.wait_for(q.get(),4)
   print("granted",ids)
   assert ids==[]
   await page.wait_for_function("document.querySelector('#state').textContent.includes('Ansluten')",timeout=3000)
   await ws.close()
   await sw.evaluate("start()")
   ws,ids=await asyncio.wait_for(q.get(),4)
   print('reconnect ok')
   await page.click('#clear')
   await asyncio.wait_for(ws.wait_closed(),3)
   await ctx.close()
asyncio.run(run())
