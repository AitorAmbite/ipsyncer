const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const {scan}=require('./tasks-html.cjs');
test('generator rejects symbolic output without touching its target',()=>{
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'tasks-html-safe-'));
 try{const docs=path.join(dir,'docs');fs.mkdirSync(docs);fs.writeFileSync(path.join(docs,'tasks.md'),'# Tasks: example\n- [ ] T001 Pending');const sentinel=path.join(dir,'sentinel');fs.writeFileSync(sentinel,'unchanged');fs.symlinkSync(sentinel,path.join(docs,'tasks.html'));assert.throws(()=>scan(docs),/no regular/);assert.equal(fs.readFileSync(sentinel,'utf8'),'unchanged');}finally{fs.rmSync(dir,{recursive:true,force:true});}
});
test('generator is deterministic and does not rewrite identical output',()=>{
 const dir=fs.mkdtempSync(path.join(os.tmpdir(),'tasks-html-normal-'));
 try{fs.writeFileSync(path.join(dir,'tasks.md'),'# Tasks: example\n- [ ] T001 Pending');scan(dir);const file=path.join(dir,'tasks.html'),html=fs.readFileSync(file,'utf8');fs.utimesSync(file,10,10);scan(dir);assert.equal(fs.readFileSync(file,'utf8'),html);assert.equal(fs.statSync(file).mtimeMs,10000);}finally{fs.rmSync(dir,{recursive:true,force:true});}
});
