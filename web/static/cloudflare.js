'use strict';
(() => {
 const $=id=>document.getElementById('cf-'+id);
 let secret='',version=0,controller=null,attempt=0,busy=false;
 const states={verified:'Verificado',denied:'Falta permiso o acceso',unverifiable:'No verificable',saved_with_warning:'Guardado con advertencia',invalid:'Credencial inválida',incomplete:'Configuración incompleta',ready:'Preparado'};
 function clean(){secret='';$('token').value='';$('save').disabled=true;}
 function cancel(){attempt++;if(controller)controller.abort();controller=null;busy=false;$('progress').textContent='';}
 function invalidate(){cancel();clean();$('zones').replaceChildren(Object.assign(document.createElement('legend'),{textContent:'Zonas que quieres gestionar (sin máximo)'}));$('checks').replaceChildren();$('message').textContent='';}
 async function request(url,body){if(busy)throw Error('Espera a que termine la comprobación.');busy=true;const mine=++attempt;controller=new AbortController();const timer=setTimeout(()=>controller.abort(),30000);$('progress').textContent='Comprobando…';
 try{const response=await fetch(url,{method:body?'POST':'GET',headers:body?{'Content-Type':'application/json'}:{},body:body?JSON.stringify(body):undefined,signal:controller.signal});const data=await response.json();if(mine!==attempt)throw Error('Resultado obsoleto.');if(!response.ok)throw Error(data.error?.message||'No se pudo completar la solicitud.');return data;}
 catch(e){if(mine!==attempt)throw Error('Resultado obsoleto.');throw Error(e.name==='AbortError'?'Se agotó el tiempo. Consulta el estado guardado antes de reintentar; el guardado podría haberse completado.':e.message);}
 finally{clearTimeout(timer);if(mine===attempt){busy=false;controller=null;$('progress').textContent='';}}
 }
 function result(r){$('checks').replaceChildren();for(const check of r.checks||[]){const li=document.createElement('li');li.textContent=(check.zone_id?check.zone_id+' · ':'')+check.capability+': '+(states[check.status]||check.status)+' — '+check.message;$('checks').append(li);}}
 async function load(){const data=await request('/api/cloudflare');version=data.version;$('revalidate').disabled=!data.configured;$('stored').textContent=data.configured?(states[data.validation.status]||data.validation.status)+'\nÚltima comprobación: '+data.validation.checked_at+'\nZonas: '+data.zones.map(z=>z.name).join(', ')+'\n'+data.validation.checks.filter(c=>c.status!=='verified').map(c=>c.message).join('\n'):'No hay token guardado.';}
 $('kind').onchange=()=>{invalidate();$('account-label').hidden=$('kind').value!=='account';if($('kind').value==='user')$('account').value='';};$('account').oninput=invalidate;$('token').oninput=()=>{cancel();secret='';$('save').disabled=true;};
 $('form').onsubmit=async e=>{e.preventDefault();if(busy)return;const value=$('token').value;$('token').value='';if(!value.trim()){$('message').textContent='Introduce el token.';return;}secret=value;const mine=attempt+1;
 try{const data=await request('/api/cloudflare/zones',{token:secret,token_kind:$('kind').value,account_id:$('kind').value==='account'?$('account').value:''});if(attempt!==mine)return;result(data);$('zones').replaceChildren(Object.assign(document.createElement('legend'),{textContent:'Selecciona las zonas'}));for(const zone of data.zones){const label=document.createElement('label');label.className='block';const input=document.createElement('input');input.type='checkbox';input.value=zone.id;label.append(input,document.createTextNode(' '+zone.name));$('zones').append(label);}$('save').disabled=data.partial||!data.zones.length;$('message').textContent=data.partial?'Listado parcial: reintenta antes de guardar.':data.zones.length?'Selecciona zonas y comprueba el token.':'No hay zonas accesibles. Revisa permisos y alcance.';if($('save').disabled)clean();}catch(e){if(attempt===mine){clean();$('message').textContent=e.message;}}
 };
 $('save').onclick=async()=>{if(busy)return;const ids=[...$('zones').querySelectorAll('input:checked')].map(i=>i.value);if(!ids.length){$('message').textContent='Selecciona al menos una zona.';return;}const mine=attempt+1;
 try{const data=await request('/api/cloudflare/configure',{token:secret,token_kind:$('kind').value,account_id:$('kind').value==='account'?$('account').value:'',zone_ids:ids,expected_version:version});if(attempt!==mine)return;result(data.validation);$('message').textContent=data.saved?'Guardado con advertencia: DNS Edit no está verificado.':'No se guardó: revisa las comprobaciones.';clean();await load();}catch(e){if(attempt===mine){clean();$('message').textContent=e.message;try{await load();}catch{}}}
 };
 $('zones').onchange=()=>{$('checks').replaceChildren();$('message').textContent='La selección se comprobará al guardar.';if(busy){cancel();clean();}};
 $('revalidate').onclick=async()=>{if(busy)return;try{const data=await request('/api/cloudflare/revalidate',{expected_version:version});result(data.validation);await load();}catch(e){$('message').textContent=e.message;}};
 addEventListener('pagehide',()=>{cancel();clean();});load().catch(e=>{$('stored').textContent=e.message;});
})();
