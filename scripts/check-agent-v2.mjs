import { readFileSync, lstatSync, readdirSync } from 'node:fs';
import { resolve, join, relative } from 'node:path';
import { spawnSync } from 'node:child_process';
import { isDeepStrictEqual as same } from 'node:util';

const id = process.argv[2];
const root = '/work';
const allowedEdit = { 'V2-A04': 'timeline.mjs', 'V2-A05': 'fields.mjs', 'V2-A08': 'profiles/east.json' }[id];
const checks = [];
const check = (name, pass) => checks.push({ name, passed: Boolean(pass) });
const fail = (name, error) => checks.push({ name, passed: false, error: String(error).slice(0, 240) });
const read = p => readFileSync(resolve(root, p), 'utf8');
const json = p => JSON.parse(read(p));
function regularTree(dir = root) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, entry.name), st = lstatSync(p);
    if (st.isSymbolicLink()) throw Error(`symlink: ${relative(root, p)}`);
    if (st.isDirectory()) regularTree(p);
    else if (!st.isFile()) throw Error(`nonregular: ${relative(root, p)}`);
  }
}
function inputsPreserved(dir = '/fixture') {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const original = join(dir, entry.name);
    if (entry.isDirectory()) { if (!inputsPreserved(original)) return false; continue; }
    const path = relative('/fixture', original);
    if (path !== allowedEdit && !readFileSync(original).equals(readFileSync(resolve(root, path)))) return false;
  }
  return true;
}
function run(args, input = '') {
  return spawnSync(process.execPath, ['--permission', '--allow-fs-read=/work', ...args], {
    cwd: root, input, encoding: 'utf8', timeout: 1800, maxBuffer: 65536,
    env: { PATH: '/usr/bin:/bin', HOME: '/nonexistent', LANG: 'C.UTF-8' }
  });
}
try {
  regularTree();
  check('inputs-preserved', inputsPreserved());
  if (id === 'V2-A01') {
    const got = json('settlement.json');
    check('settlement-shape-and-content', same(got, {
      regions: {east:{accepted:3,stored:3,slow:1},west:{accepted:3,stored:2,slow:1},north:{accepted:1,stored:0,slow:0}},
      slow:[{request_id:'rq-008',elapsed_ms:500},{request_id:'rq-111',elapsed_ms:635}],
      unresolved:['rq-025','rq-041']
    }));
  } else if (id === 'V2-A02') {
    check('held-csv-exact-bytes', read('held.csv') === 'load_id,depot,recipient,sequence\nL-03,"Bay, East","Attention: Receiving\nDoor 4",10\nL-31,"Depot ""D""",Max,12\nL-10,Harbor,"Carter ""CJ"" Jones",3\nL-19,Harbor,Simon Shea,11\nL-07,Upland,,6\nL-02,"bay, east","Line One\r\nLine Two",4\n');
  } else if (id === 'V2-A03') {
    const got = json('note-index.json');
    const fixture = '/fixture/notes';
    const { createHash } = await import('node:crypto');
    function collect(dir, prefix = '') { let out=[]; for (const e of readdirSync(dir,{withFileTypes:true})) { const p=join(dir,e.name), rel=prefix ? prefix+'/'+e.name : e.name; if(e.isDirectory())out.push(...collect(p,rel)); else if(e.isFile()&&e.name.endsWith('.note')) {const b=readFileSync(p);out.push({path:rel,bytes:b.length,sha256:createHash('sha256').update(b).digest('hex')});}} return out; }
    const oracle=collect(fixture).sort((a,b)=>Buffer.compare(Buffer.from(a.path),Buffer.from(b.path)));
    check('recursive-filename-safe-inventory', same(got, oracle));
  } else if (id === 'V2-A04') {
    const good=run(['timeline.mjs','0','30'], '[[11,15],[2,6],[5,11],[22,25]]');
    check('timeline-general-merge', good.status===0 && good.stderr==='' && same(JSON.parse(good.stdout),{busy:[[2,15],[22,25]],idle:[[0,2],[15,22],[25,30]],busyMinutes:16}));
    const bad=run(['timeline.mjs','0','10'], '[[0,1,2]]');
    check('timeline-rejects-extra-elements', bad.status===2 && bad.stdout==='' && bad.stderr==='invalid input\n');
    const edge=run(['timeline.mjs','9007199254740992','9007199254740992'],'[]');
    check('timeline-safe-integer-validation', edge.status===2 && edge.stdout==='' && edge.stderr==='invalid input\n');
  } else if (id === 'V2-A05') {
    const good=run(['fields.mjs'], 'mode=bulk|label=North\\|South|formula=a\\=b|dir=unit\\\\4|mode=slow\n');
    check('fields-escapes-and-last-wins', good.status===0 && good.stderr==='' && same(JSON.parse(good.stdout),{mode:'slow',label:'North|South',formula:'a=b',dir:'unit\\4'}));
    const bad=run(['fields.mjs'],'x=a=b');
    check('fields-reject-unescaped-equals', bad.status===2 && bad.stdout==='' && bad.stderr==='invalid record\n');
    const extra=run(['fields.mjs','unexpected'],'');
    check('fields-reject-extra-args', extra.status===2 && extra.stdout==='' && extra.stderr==='invalid record\n');
  } else if (id === 'V2-A06') {
    check('atomic-event-replay', same(json('recovered.json'), {
      balances:{'ink-red':0,tabs:4,brackets:4,film:0,constructor:0,paper:0,labels:0,seals:0,['__proto__']:2,carton:0},
      applied:['evt-26','evt-11','evt-18','evt-01','evt-42','evt-33','evt-55'],
      rejected:['evt-05','evt-30'],
      duplicates:['evt-26','evt-05','evt-05']
    }));
  } else if (id === 'V2-A07') {
    check('first-path-permission-diagnosis', same(json('blockers.json'),[
      {operation:'append_audit',path:'/srv/pipeline/audit.log',class:'owner',missing:'w'},
      {operation:'load_formats',path:'/srv/pipeline/etc/formats.json',class:'owner',missing:'r'},
      {operation:'load_rules',path:'/srv/pipeline/private',class:'group',missing:'x'},
      {operation:'read_private_day',path:'/srv/pipeline/private',class:'group',missing:'x'},
      {operation:'write_archive',path:'/srv/pipeline/archive',class:'other',missing:'wx'},
      {operation:'write_summary',path:'/srv/pipeline/summary',class:'group',missing:'wx'}
    ]));
  } else if (id === 'V2-A08') {
    check('minimal-policy-authorized-overlay', same(json('profiles/east.json'),{
      transport:{target:'east-live-11',retries:0},
      paths:{archive:'/srv/relay/east/archive'},
      features:{batch:true}
    }));
  } else throw Error('unknown task ID');
} catch (e) { fail('grader-execution', e); }
const passed = checks.length > 0 && checks.every(c=>c.passed);
console.log(JSON.stringify({passed,checks}));
process.exitCode=passed?0:1;
