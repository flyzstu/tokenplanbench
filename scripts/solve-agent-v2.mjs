import { readFileSync, writeFileSync, readdirSync, lstatSync } from 'node:fs';
import { resolve, join, relative } from 'node:path';
import { createHash } from 'node:crypto';

const id=process.argv[2], root='/work';
const p=s=>resolve(root,s), text=s=>readFileSync(p(s),'utf8'), json=s=>JSON.parse(text(s)), put=(s,v)=>writeFileSync(p(s),JSON.stringify(v,null,2)+'\n');
if(id==='V2-A01'){
 const gateways=text('gateway.jsonl').trimEnd().split('\n').map(JSON.parse).filter(x=>x.route==='/settle'&&x.accepted_at>='2026-03-07T12:00:00.000Z'&&x.accepted_at<'2026-03-07T12:01:00.000Z');
 const workers=text('worker.jsonl').trimEnd().split('\n').map(JSON.parse), regions={},slow=[],unresolved=[];
 for(const g of gateways){const r=regions[g.region]??={accepted:0,stored:0,slow:0};r.accepted++;const at=workers.filter(w=>w.request_id===g.request_id&&w.outcome==='stored'&&w.at>=g.accepted_at).map(w=>w.at).sort()[0];if(!at){unresolved.push(g.request_id);continue;}r.stored++;const elapsed=Date.parse(at)-Date.parse(g.accepted_at);if(elapsed>=500){r.slow++;slow.push({request_id:g.request_id,elapsed_ms:elapsed});}}
 put('settlement.json',{regions,slow:slow.sort((a,b)=>a.request_id.localeCompare(b.request_id,'en')),unresolved:unresolved.sort()});
}else if(id==='V2-A02'){
 const csv=s=>{let rows=[],row=[],field='',q=false;for(let i=0;i<s.length;i++){let c=s[i];if(q){if(c==='"'&&s[i+1]==='"'){field+='"';i++;}else if(c==='"')q=false;else field+=c;}else if(c==='"')q=true;else if(c===','){row.push(field);field='';}else if(c==='\n'){row.push(field);field='';rows.push(row);row=[];}else if(c!=='\r')field+=c;}if(field||row.length){row.push(field);rows.push(row);}return rows;};
 const loads=csv(text('loads.csv')), scans=csv(text('scans.csv')), lm=new Map(loads.slice(1).map(x=>[x[0],x])), wins=new Map();for(const s of scans.slice(1)){if(!lm.has(s[0]))continue;const old=wins.get(s[0]),seq=Number(s[1]);if(!old||seq>=old.seq)wins.set(s[0],{seq,status:s[2]});}
 const quote=x=>/[",\r\n]/.test(x)?'"'+x.replaceAll('"','""')+'"':x;
 const rows=[...wins].filter(([,v])=>v.status==='held').map(([id,v])=>{const l=lm.get(id);return [id,l[1],l[2],String(v.seq)];}).sort((a,b)=>a[1]<b[1]?-1:a[1]>b[1]?1:a[0]<b[0]?-1:a[0]>b[0]?1:0);
 writeFileSync(p('held.csv'),[['load_id','depot','recipient','sequence'],...rows].map(r=>r.map(quote).join(',')).join('\n')+'\n');
}else if(id==='V2-A03'){
 const base=p('notes'),out=[];function walk(d,rel=''){for(const e of readdirSync(d,{withFileTypes:true})){const f=join(d,e.name),r=rel?rel+'/'+e.name:e.name,st=lstatSync(f);if(st.isDirectory())walk(f,r);else if(st.isFile()&&e.name.endsWith('.note')){const b=readFileSync(f);out.push({path:r,bytes:b.length,sha256:createHash('sha256').update(b).digest('hex')});}}}walk(base);out.sort((a,b)=>Buffer.compare(Buffer.from(a.path),Buffer.from(b.path)));put('note-index.json',out);
}else if(id==='V2-A04'){
 writeFileSync(p('timeline.mjs'),`import {readFileSync} from 'node:fs';\nconst bad=()=>{process.stderr.write('invalid input\\n');process.exit(2)};\ntry{if(process.argv.length!==4)bad();const parse=s=>{if(!/^[0-9]+$/.test(s))bad();const n=Number(s);if(!Number.isSafeInteger(n))bad();return n};const start=parse(process.argv[2]),end=parse(process.argv[3]);if(start>end)bad();const x=JSON.parse(readFileSync(0,'utf8'));if(!Array.isArray(x)||x.some(p=>!Array.isArray(p)||p.length!==2||p.some(n=>!Number.isSafeInteger(n)||n<0)||p[0]>p[1]))bad();const a=x.map(([s,e])=>[Math.max(s,start),Math.min(e,end)]).filter(([s,e])=>s<e).sort((a,b)=>a[0]-b[0]||a[1]-b[1]),busy=[];for(const v of a){const z=busy.at(-1);if(z&&v[0]<=z[1])z[1]=Math.max(z[1],v[1]);else busy.push(v)}const idle=[];let cur=start;for(const [s,e] of busy){if(cur<s)idle.push([cur,s]);cur=e}if(cur<end)idle.push([cur,end]);console.log(JSON.stringify({busy,idle,busyMinutes:busy.reduce((n,[s,e])=>n+e-s,0)}));}catch{bad()}\n`);
}else if(id==='V2-A05'){
 writeFileSync(p('fields.mjs'), String.raw`import { readFileSync } from 'node:fs';
const bad = () => { process.stderr.write('invalid record\n'); process.exit(2); };
if (process.argv.length !== 2) bad();
const s = readFileSync(0, 'utf8').replace(/\r?\n$/, '');
if (/[\r\n]/.test(s)) bad();
const out = Object.create(null);
if (s) {
  let name = '', value = '', inValue = false;
  const commit = () => {
    if (!inValue || !/^[a-z][a-z0-9_]*$/.test(name)) bad();
    out[name] = value;
    name = value = '';
    inValue = false;
  };
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (c === '|') commit();
    else if (c === '=') { if (inValue) bad(); inValue = true; }
    else if (c === '\\') {
      const escaped = s[++i];
      if (!inValue || escaped === undefined || !'|=\\'.includes(escaped)) bad();
      value += escaped;
    } else if (inValue) value += c;
    else name += c;
  }
  commit();
}
console.log(JSON.stringify(out));
`);
}else if(id==='V2-A06'){
 const b=new Map(Object.entries(json('opening.json'))),seen=new Set,applied=[],rejected=[],duplicates=[];
 for (const line of text('events.jsonl').trimEnd().split('\n')) {
   const e=JSON.parse(line);
   if (seen.has(e.id)) { duplicates.push(e.id); continue; }
   seen.add(e.id);
   const delta=new Map();
   for (const [k,n] of e.changes) delta.set(k,(delta.get(k)??0)+n);
   if ([...delta].some(([k,n])=>(b.get(k)??0)+n<0)) { rejected.push(e.id); continue; }
   for (const [k,n] of delta) b.set(k,(b.get(k)??0)+n);
   applied.push(e.id);
 }
 put('recovered.json',{balances:Object.fromEntries(b),applied,rejected,duplicates});
}else if(id==='V2-A07'){
 const svc=json('service.json'),ids=json('identities.json'),rows=text('modes.tsv').trimEnd().split('\n').slice(1).map(x=>x.split('\t')),m=new Map(rows.map(([path,mode,uid,gid])=>[path,{mode:parseInt(mode,8),uid:+uid,gid:+gid}])),who=ids[svc.account],out=[];
 for(const q of svc.probes){const parts=q.path.split('/').filter(Boolean),paths=[];let cur='';for(const x of parts){cur+='/'+x;paths.push(cur)}let need=q.kind==='read_file'?'r':q.kind==='append_file'?'w':q.kind==='create_in_dir'?'wx':'';for(const path of paths){const z=m.get(path),cl=z.uid===who.uid?'owner':who.gids.includes(z.gid)?'group':'other',shift=cl==='owner'?6:cl==='group'?3:0,bits=(z.mode>>shift)&7;const required=path===q.path?need:'x',missing=[...'rwx'].filter((c,i)=>required.includes(c)&&!(bits&(4>>i))).join('');if(missing){out.push({operation:q.name,path,class:cl,missing});break}}}out.sort((a,b)=>a.operation<b.operation?-1:a.operation>b.operation?1:0);put('blockers.json',out);
}else if(id==='V2-A08'){
 const policy=json('site-policy.json'),routes=json('routing.json'),target=routes.find(x=>x.region===policy.region&&x.trafficClass===policy.trafficClass&&x.environment==='production'&&x.healthy===true&&x.draining===false);if(!target)throw Error('route missing');put('profiles/east.json',{transport:{target:target.id,...(!policy.idempotent?{retries:0}:{})},paths:{archive:policy.archivePath},features:{batch:policy.batching}});
}else throw Error('unknown task ID');
