import test from 'node:test';
import assert from 'node:assert/strict';
import { compare,sides,scriptLanguage } from '../src/lib/practice.ts';

test('speech does not leak a cloze deletion or read markup',()=>{
  const text=sides('An <b>atom</b> has {{c1::electrons}} and {{c2::protons}}','Extra',1);
  assert.equal(text.cue,'An atom has  …  and protons');
  assert.equal(text.answer,'electrons');
});
test('generic script detection and optional reading',()=>{
  assert.equal(scriptLanguage('שלום'),'he');
  assert.equal(scriptLanguage('Καλημέρα'),'el');
  assert.equal(scriptLanguage('ありがとう'),'ja');
  const back=sides('Hello','<b>Bonjour</b>\n\nPronunciation: bon-zhoor\n<i>Bonjour Marie</i>');
  assert.equal(sides('Hello','שלום (shalom)').answer,'שלום');
  assert.equal(sides('Term','Full term\n(abbreviation)').reading,undefined);
  assert.equal(back.answer,'Bonjour');
  assert.equal(back.reading,'bon-zhoor');
  assert.equal(back.rest,'<i>Bonjour Marie</i>');
});
test('writing comparison ignores case and normalization, shows insertions',()=>{
  assert.equal(compare('Cafe\u0301','café').every(r=>r.kind==='same'),true);
  assert.deepEqual(compare('cat','chat').filter(r=>r.kind!=='same'),[{kind:'missing',text:'h'}]);
  assert.equal(compare('a'.repeat(500),'abc'),null);
});
