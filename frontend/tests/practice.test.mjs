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

import { speechLanguage, autoVoice, spokenText } from '../src/lib/practice.ts';
test('the first line governs pronunciation even if the detector prefers the gloss',()=>{
  const text=sides('Hi','<b>שלום</b>\nExample: Hello, how are you?');
  assert.equal(text.spoken,'שלום');
  assert.equal(speechLanguage(text.spoken,'en','en-US'),'he');
  assert.equal(speechLanguage('日本語です','en','en-US'),'ja');
  assert.equal(speechLanguage('Дякую','uk','en-US'),'uk');
  assert.equal(speechLanguage('Come stai?','it','en-US'),'it');
  assert.equal(sides('Term','Part one\nPart two').spoken,'Part one\nPart two');
  assert.equal(spokenText('[image] Name? [audio]'),'Name?');
});
test('use a matching local voice, respect regional preference and avoid an unrelated default',()=>{
  const local=(lang,def=false)=>({name:lang,lang,localService:true,default:def});
  const voices=[local('en-AU'),local('en_US',true),local('iw_IL'),{...local('it-IT'),localService:false}];
  assert.equal(autoVoice(voices,'he','en-US').lang,'iw_IL');
  assert.equal(autoVoice(voices,'en','en-US').lang,'en_US');
  assert.equal(autoVoice(voices,'it','en-US'),undefined);
});
