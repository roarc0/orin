import test from 'node:test';
import assert from 'node:assert/strict';
import {presets,directions,layoutOf,visibleFields} from '../src/lib/templates.ts';

test('directions only reveal answer fields after recall',()=>{
 const l={...presets[0],reverse:true,listen:true};
 assert.deepEqual(directions(l),['front','reverse','listen']);
 for(const [direction,keys] of [['front',['front']],['reverse',['back']],['listen',[]]]){
   assert.deepEqual(visibleFields(l,direction,false).map(f=>f.key),keys);
   assert.ok(visibleFields(l,direction,true).some(f=>f.key==='x2'));
 }
 assert.deepEqual(visibleFields(l,'listen',true).map(f=>f.key),['back','front','x2','x3']);
 assert.ok(layoutOf(JSON.stringify(l)));
 for(const field of [{key:'back',label:'duplicate'},{key:'x5',label:'Unsafe',color:'url(a)'},{key:'x4',label:'{{script}}'}]){
  assert.equal(layoutOf(JSON.stringify({...l,fields:[...l.fields,field]})),undefined);
 }
});
