import test from 'node:test';
import assert from 'node:assert/strict';
import { combinedBack,duplicateSets } from '../src/lib/maintenance.ts';

test('prefer a studied note, preserve distinct answers and exclude images and clozes',()=>{
  const card=(front,back,reviewCount=0)=>({fields:{front,back},reviewCount,cardTypeId:'basic',suspended:false});
  const first=card('Capital of Italy?', '<b>Rome</b>',12);
  const extra=card('capital of Italy','Roma');
  const groups=duplicateSets([extra,card('Capital of ITALY?','Rome'),first,
    card('Capital of Italy?', '<img src="diagram">'),{...first,cardTypeId:'cloze'},card('Capital of Spain?','Madrid')]);
  assert.equal(groups.length,1);
  assert.equal(groups[0].length,3);
  assert.equal(groups[0][0],first);
  assert.equal(combinedBack(groups[0]),'<b>Rome</b>\nRoma');
});
