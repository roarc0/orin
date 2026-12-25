import test from 'node:test';
import assert from 'node:assert/strict';
import { bookmark, parseBookmark, resumeURL } from '../src/lib/library.ts';

const progress={deck:'',practice:true,quick:false,completed:1,mode:'write',offset:'',ratings:[null,1],revealed:false,
  ids:['next'],missed:['first'],typed:'my answer',custom:{topic:'A & B',focus:'recent',minutes:5,count:0}};

test('resume preserves the focus, topic and timer without exposing an answer in the URL or local storage',t=>{
  const saved=parseBookmark(JSON.stringify(progress));
  assert.deepEqual(saved,progress);
  assert.equal(resumeURL(saved),'/review?resume=1&session=custom&minutes=5&focus=recent&topic=A+%26+B');
  const storage=new Map();
  globalThis.localStorage={getItem:k=>storage.get(k),setItem:(k,v)=>storage.set(k,v),removeItem:k=>storage.delete(k)};
  t.after(()=>delete globalThis.localStorage);
  bookmark('alice',saved);
  assert.equal(bookmark('alice').typed,undefined);
  assert.deepEqual(bookmark('alice').missed,['first']);
  assert.equal(bookmark('bob'),undefined);
  bookmark('alice',null);
  assert.equal(bookmark('alice'),undefined);
});

test('bad resume state cannot restore an invalid rating or missing list',()=>{
  for(const partial of [{last:{rating:9,id:"42",card:"first",next:""}},{missed:"first"},{ids:[]},{mode:"unknown"}])
    assert.equal(parseBookmark(JSON.stringify({...progress,...partial})),undefined);
  assert.equal(resumeURL({...progress,deck:'one',custom:null}),'/review?resume=1&deck=one&practice=1');
});

test('resume preserves the exam deck and remaining session cap',()=>{
  const deck={...progress,practice:false,deck:'one',custom:{topic:'',focus:'',minutes:0,count:12}};
  assert.equal(resumeURL(deck),'/review?resume=1&deck=one&session=custom&cards=12');
});
