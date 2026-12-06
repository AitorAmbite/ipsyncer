#!/usr/bin/env node
const fs = require('node:fs');
const path = require('node:path');
const root = path.resolve(__dirname, '..');
const escape = s => s.replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const css = fs.readFileSync(path.join(__dirname,'tasks-html/style.css'),'utf8');
const js = fs.readFileSync(path.join(__dirname,'tasks-html/review.js'),'utf8');
function inline(s) {
  return s.split(/(`[^`]+`)/g).map(part => {
    if(part.startsWith('`') && part.endsWith('`')) return `<code>${escape(part.slice(1,-1))}</code>`;
    return escape(part).replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/(^|\s)((?:[\w.-]+\/)+[\w./-]+)/g,'$1<code class="path">$2</code>');
  }).join('');
}
function render(source, origin) {
  const lines=source.replace(/\r\n?/g,'\n').split('\n');
  const title=(lines.find(l=>/^# /.test(l))||'# Tareas').slice(2).replace(/^Tasks:\s*/, '');
  const sections=[], meta=[], stories=new Set();
  let current=null, list=false, fenced=false, code=[];
  const ensure=()=>{if(!current){current={id:'f'+(sections.length+1),title:'Contexto',body:''};sections.push(current);}};
  const close=()=>{if(list){current.body+='</ul>';list=false;}};
  const flushCode=()=>{ensure();current.body+='<pre><code>'+escape(code.join('\n'))+'</code></pre>';code=[];};
  for(const line of lines) {
    if(/^```/.test(line)){close();if(fenced)flushCode();fenced=!fenced;continue;}
    if(fenced){code.push(line);continue;}
    if(/^# /.test(line)||/^\s*---\s*$/.test(line)||!line.trim())continue;
    const h=/^(#{2,6}) (.*)$/.exec(line);
    if(h){close();if(h[1].length===2){current={id:'f'+(sections.length+1),title:h[2],body:''};sections.push(current);}else{ensure();current.body+=`<h3>${inline(h[2])}</h3>`;}continue;}
    const m=/^\*\*([^*]+)\*\*:\s*(.*)$/.exec(line);
    if(m&&!current){meta.push(`<div><dt>${escape(m[1])}</dt><dd>${inline(m[2])}</dd></div>`);continue;}
    ensure();
    const t=/^(\s*)- \[([ xX])\]\s+(T[\w.-]+)\s+(.*)$/.exec(line);
    if(t){
      if(!list){current.body+='<ul class="tasks">';list=true;}
      let desc=t[4];const par=/\[P\]/.test(desc);const story=(/\[(US\d+)\]/.exec(desc)||[])[1]||'';
      if(story)stories.add(story);
      desc=desc.replace(/\[(?:P|US\d+)\]\s*/g,'');
      const done=t[2]!==' ',id=escape(t[3]);
      current.body+=`<li class="task${done?' done':''}${t[1]?' sub':''}" data-id="${id}" data-done="${done?1:0}" data-par="${par?1:0}" data-story="${story}"><label class="rv" title="Marcar como revisada"><input type="checkbox" class="rvc" aria-label="Revisada ${id}"></label><span class="tid">${id}</span><span class="state">${done?'hecha':'pendiente'}</span><div class="body"><div class="desc">${par?'<span class="tag par">paralelo</span>':''}${story?`<span class="tag us">${story}</span>`:''}${inline(desc)}</div><div class="note"><textarea aria-label="Comentario ${id}" placeholder="Comentario para esta tarea…" rows="2"></textarea></div></div><button class="nb" title="Añadir comentario" aria-label="Comentar ${id}">✎</button></li>`;
    }else{close();if(/^>/.test(line))current.body+=`<blockquote>${inline(line.replace(/^>\s?/,''))}</blockquote>`;else if(/^\s*- /.test(line))current.body+=`<ul class="plain"><li>${inline(line.replace(/^\s*- /,''))}</li></ul>`;else current.body+=`<p class="meta">${inline(line)}</p>`;}
  }
  if(fenced)flushCode();close();
  return `<!DOCTYPE html>
<html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Revisión · ${escape(title)}</title><style>${css}</style></head><body>
<header class="top"><div class="wrap"><h1>${escape(title)}</h1><div class="src">Origen: ${escape(origin)}</div><div class="prog"><span id="pDone"></span><div class="bar"><i id="bDone"></i></div><span id="pRev"></span><div class="bar rv"><i id="bRev"></i></div></div><div class="tools"><input type="search" id="q" aria-label="Buscar tareas" placeholder="Buscar (ID, texto, ruta)…"><select id="story" aria-label="Historia"><option value="">Todas las historias</option>${[...stories].sort().map(s=>`<option value="${s}">${s}</option>`).join('')}</select><label><input type="checkbox" id="fPend"> solo pendientes</label><label><input type="checkbox" id="fPar"> solo paralelas [P]</label><label><input type="checkbox" id="fNoRev"> sin revisar</label><button id="exp">Copiar comentarios (MD)</button><button id="reset">Limpiar revisión</button></div></div></header>
<main><dl class="metabox">${meta.join('')}</dl><nav class="toc">${sections.map(s=>`<a href="#${s.id}">${escape(s.title)}</a>`).join('')}</nav>${sections.map(s=>`<section class="phase" id="${s.id}"><h2><span>${escape(s.title)}</span><span class="pc" data-phase="${s.id}"></span></h2>${s.body}</section>`).join('\n')}</main><script>${js}</script></body></html>\n`;
}
function scan(dir) {
  if (!fs.existsSync(dir)) return;
  const directory=fs.lstatSync(dir);if(directory.isSymbolicLink()||!directory.isDirectory())throw Error('Directorio de tareas no regular');
  for (const entry of fs.readdirSync(dir, {withFileTypes:true}).sort((a,b)=>a.name.localeCompare(b.name))) {
    const file = path.join(dir, entry.name);
    if (entry.isDirectory()) scan(file);
    else if (entry.isFile() && /^(tasks|task)\.md$/.test(entry.name)) {
      const output=file.replace(/\.md$/,'.html'), html=render(fs.readFileSync(file,'utf8'),path.relative(root,file));
      writeOutput(output,html);
    }
  }
}
function writeOutput(output,html) {
  try {
    const stat=fs.lstatSync(output);
    if(stat.isSymbolicLink()||!stat.isFile())throw Error('Salida HTML no regular: '+output);
    const fd=fs.openSync(output,fs.constants.O_RDONLY|fs.constants.O_NOFOLLOW);
    try {if(!fs.fstatSync(fd).isFile())throw Error('Salida HTML no regular');if(fs.readFileSync(fd,'utf8')===html)return;}finally{fs.closeSync(fd);}
  }catch(e){if(e.code!=='ENOENT')throw e;}
  const temp=fs.mkdtempSync(path.join(path.dirname(output),'.tasks-html-'));
  try {const file=path.join(temp,'output');fs.writeFileSync(file,html,{flag:'wx',mode:0o600});fs.renameSync(file,output);}finally{fs.rmSync(temp,{recursive:true,force:true});}
}
if(require.main===module)scan(path.join(root,'specs'));
module.exports={render,scan};
