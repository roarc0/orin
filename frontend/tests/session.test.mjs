import test from 'node:test';
import assert from 'node:assert/strict';
import { blend, clock, loadChoice, requeue, restoreQueue, saveChoice } from '../src/lib/session.ts';
import { parseBookmark, resumeURL } from '../src/lib/library.ts';

const due=n=>Array.from({length:n},(_,i)=>({id:'d'+i,isDue:true}));
const early=n=>Array.from({length:n},(_,i)=>({id:'r'+i,isDue:false}));
const ids=list=>list.map(c=>c.id).join(' ');

test('refreshers are occasional while cards are due and fill an otherwise empty session',()=>{
  const {cards,rest}=blend(due(12),early(3));
  assert.equal(ids(cards),'d0 d1 d2 d3 d4 d5 r0 d6 d7 d8 d9 d10 d11 r1');
  assert.equal(ids(rest),'r2');
  assert.equal(ids(blend([],early(2)).cards),'r0 r1');
});

test('a missed card comes back later as practice, at most twice',()=>{
  const [card,...queue]=due(8);
  const next=requeue(queue,card,0);
  assert.equal(next[5].id,'d0');
  assert.equal(next[5].isDue,false);
  assert.equal(ids(requeue([],card,1)),'d0');
  assert.equal(requeue(queue,card,2),queue);
});

test('resuming keeps practice cards and drops due cards that are no longer available',()=>{
  const saved=new Map([['miss',{id:'miss',isDue:false}],['held',{id:'held',isDue:true}]]);
  assert.equal(ids(restoreQueue(['d1','miss','held'],due(3),saved)),'d1 miss d0 d2');
});

test('a smart session resumes with its decks and extra time',()=>{
  const saved={deck:'',practice:false,quick:false,completed:3,mode:'standard',offset:'',ratings:[],revealed:false,ids:['x'],extra:600,
    custom:{focus:'smart',topic:'',minutes:10,count:0,decks:['a','b']}};
  assert.deepEqual(parseBookmark(JSON.stringify(saved)),saved);
  assert.equal(resumeURL(saved),'/review?resume=1&session=smart&minutes=10&decks=a%2Cb');
  assert.equal(resumeURL({...saved,custom:{focus:'smart',topic:'',minutes:0,count:20}}),'/review?resume=1&session=smart&cards=20');
  assert.equal(parseBookmark(JSON.stringify({...saved,custom:{...saved.custom,decks:'a'}})),undefined);
  assert.equal(clock(65),'1:05');
});

test('the last goal is remembered per account and damaged storage falls back to defaults',t=>{
  const storage=new Map();
  globalThis.localStorage={getItem:k=>storage.get(k)??null,setItem:(k,v)=>storage.set(k,v)};
  t.after(()=>delete globalThis.localStorage);
  const defaults={unit:'minutes',minutes:15,cards:20,decks:[]};
  const choice={unit:'cards',minutes:30,cards:50,decks:['a']};
  saveChoice('alice',choice);
  assert.deepEqual(loadChoice('alice'),choice);
  assert.deepEqual(loadChoice('bob'),defaults);
  for(const bad of ['{','null','{"unit":"x","minutes":0,"cards":"9","decks":3}']){
    storage.set('orin:session:bob',bad);
    assert.deepEqual(loadChoice('bob'),defaults);
  }
});
