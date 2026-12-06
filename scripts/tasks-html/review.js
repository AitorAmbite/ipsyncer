
(function(){
  var KEY='speckit-review:'+document.querySelector('.src').textContent;
  var pDone=document.getElementById('pDone'),bDone=document.getElementById('bDone'),pRev=document.getElementById('pRev'),bRev=document.getElementById('bRev');
  var q=document.getElementById('q'),story=document.getElementById('story'),fPend=document.getElementById('fPend'),fPar=document.getElementById('fPar'),fNoRev=document.getElementById('fNoRev'),exp=document.getElementById('exp'),reset=document.getElementById('reset');
  var st={rev:{},notes:{}};
  try{st=JSON.parse(localStorage.getItem(KEY))||st}catch(e){}
  if(!st||typeof st!=='object'||!st.rev||typeof st.rev!=='object'||!st.notes||typeof st.notes!=='object')st={rev:{},notes:{}};
  function save(){try{localStorage.setItem(KEY,JSON.stringify(st))}catch(e){}}
  var tasks=[].slice.call(document.querySelectorAll('.task'));
  tasks.forEach(function(li){
    var id=li.dataset.id,cb=li.querySelector('.rvc'),ta=li.querySelector('textarea'),nb=li.querySelector('.nb'),note=li.querySelector('.note');
    cb.checked=!!st.rev[id]; li.classList.toggle('reviewed',cb.checked);
    if(typeof st.notes[id]==='string' && st.notes[id]){ta.value=st.notes[id];nb.classList.add('has');note.classList.add('open')}
    cb.onchange=function(){st.rev[id]=cb.checked;li.classList.toggle('reviewed',cb.checked);save();stats();filter()};
    nb.onclick=function(){note.classList.toggle('open');if(note.classList.contains('open'))ta.focus()};
    ta.oninput=function(){var v=ta.value.trim();if(v)st.notes[id]=v;else delete st.notes[id];nb.classList.toggle('has',!!v);save()};
  });
  function stats(){
    var n=tasks.length,d=tasks.filter(function(t){return t.dataset.done==='1'}).length,r=tasks.filter(function(t){return t.classList.contains('reviewed')}).length;
    pDone.textContent='Hechas '+d+'/'+n; bDone.style.width=(n?d/n*100:0)+'%';
    pRev.textContent='Revisadas '+r+'/'+n; bRev.style.width=(n?r/n*100:0)+'%';
    [].forEach.call(document.querySelectorAll('.pc'),function(el){
      var ts=[].slice.call(document.getElementById(el.dataset.phase).querySelectorAll('.task'));
      var dd=ts.filter(function(t){return t.dataset.done==='1'}).length;
      el.textContent=ts.length?dd+'/'+ts.length+' hechas':'';
    });
  }
  function filter(){
    var s=q.value.toLowerCase(),sty=story.value;
    tasks.forEach(function(t){
      var ok=(!s||t.textContent.toLowerCase().indexOf(s)>-1)&&(!sty||t.dataset.story===sty)&&
        (!fPend.checked||t.dataset.done==='0')&&(!fPar.checked||t.dataset.par==='1')&&(!fNoRev.checked||!t.classList.contains('reviewed'));
      t.classList.toggle('hidden',!ok);
    });
  }
  [q,story,fPend,fPar,fNoRev].forEach(function(e){e.oninput=e.onchange=filter});
  exp.onclick=function(){
    var out='# Comentarios de revisión · '+document.title.replace('Revisión · ','')+'\n\n',c=0;
    tasks.forEach(function(t){var n=st.notes[t.dataset.id];if(typeof n==='string' && n){c++;out+='- **'+t.dataset.id+'** — '+n.replace(/\n/g,' ')+'\n'}});
    if(!c)out+='_Sin comentarios._\n';
    (navigator.clipboard?navigator.clipboard.writeText(out):Promise.reject()).then(function(){exp.textContent='¡Copiado!'},function(){prompt('Copia:',out)});
    setTimeout(function(){exp.textContent='Copiar comentarios (MD)'},1500);
  };
  reset.onclick=function(){if(confirm('¿Borrar marcas de revisión y comentarios?')){st={rev:{},notes:{}};save();location.reload()}};
  stats();filter();
})();
