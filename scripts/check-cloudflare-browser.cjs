const assert = require('node:assert/strict');
const fs = require('node:fs');
const {chromium} = require('playwright');
async function main(){
 const browser=await chromium.launch();
 try{
 const page=await browser.newPage({viewport:{width:390,height:844}});const errors=[];page.on('pageerror',e=>errors.push(e.message));
 let saved=false,hang=false;const checks=[{capability:'dns_edit',status:'unverifiable',message:'Zone / DNS / Edit: no verificable'}];
 const zones=Array.from({length:30},(_,i)=>({id:i.toString(16).padStart(32,'0'),name:'Zona '+i}));
 await page.route('https://ipsyncer.test/**',async route=>{const url=new URL(route.request().url());let data={};
 if(url.pathname==='/settings/cloudflare')return route.fulfill({contentType:'text/html',body:fs.readFileSync('web/templates/cloudflare.html','utf8').replace('{{template "head" .}}','<!doctype html><html lang="es"><head><meta charset="utf-8"><title>Cloudflare</title></head>')});
 if(url.pathname==='/static/cloudflare.js')return route.fulfill({contentType:'application/javascript',body:fs.readFileSync('web/static/cloudflare.js','utf8')});
 if(url.pathname==='/api/cloudflare')data=saved?{configured:true,version:1,zones,validation:{status:'saved_with_warning',checked_at:'2026-12-06',checks}}:{configured:false,version:0};
 if(url.pathname==='/api/cloudflare/zones'){const body=route.request().postDataJSON();assert.equal(body.token_kind,'user');assert.equal(body.account_id,'');if(hang)return;data={zones,checks:[],partial:false};}
 if(url.pathname==='/api/cloudflare/configure'){const body=route.request().postDataJSON();assert.equal(body.zone_ids.length,30);assert.equal(body.token,'browser-fixture');saved=true;data={saved:true,validation:{status:'saved_with_warning',checks}};}
 if(url.pathname==='/api/cloudflare/revalidate')data={validation:{status:'saved_with_warning',checks}};
 return route.fulfill({contentType:'application/json',body:JSON.stringify(data)});
 });
 await page.goto('https://ipsyncer.test/settings/cloudflare');await page.getByText('No hay token guardado.',{exact:true}).waitFor();
 await page.locator('#cf-kind').selectOption('account');await page.locator('#cf-account').fill('a'.repeat(32));await page.locator('#cf-kind').selectOption('user');assert.equal(await page.locator('#cf-account').inputValue(),'');await page.locator('#cf-token').fill('browser-fixture');await page.locator('#cf-discover').click();await page.locator('#cf-zones input').last().waitFor();assert.equal(await page.locator('#cf-token').inputValue(),'');assert.equal(await page.locator('#cf-zones input').count(),30);
 for(const input of await page.locator('#cf-zones input').all())await input.check();await page.locator('#cf-save').click();await page.getByText('Guardado con advertencia: DNS Edit no está verificado.',{exact:true}).waitFor();await page.locator('#cf-stored').filter({hasText:'Guardado con advertencia'}).waitFor();assert.equal(await page.locator('#cf-token').inputValue(),'');
 await page.locator('#cf-revalidate').click();await page.locator('#cf-checks').filter({hasText:'No verificable'}).waitFor();
 await page.clock.install();hang=true;await page.locator('#cf-token').fill('timeout-fixture');await page.locator('#cf-discover').click();await page.clock.fastForward(31000);await page.locator('#cf-message').filter({hasText:'Se agotó el tiempo'}).waitFor();assert.equal(await page.locator('#cf-progress').textContent(),'');assert.equal(await page.locator('#cf-token').inputValue(),'');assert.deepEqual(errors,[]);
 console.log('PASS CloudflareBrowser: 30 zonas, token oculto/limpio, guardado con advertencia, revalidación y timeout recuperable.');
 }finally{await browser.close()}
}
main().catch(e=>{console.error(e);process.exitCode=1});
