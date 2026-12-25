import test from 'node:test';
import assert from 'node:assert/strict';
import {phrases,speechPlan,localSpeechURL} from '../src/lib/speech.ts';

test('split translations, preserve Japanese script combinations and omit media placeholders',()=>{
  assert.deepEqual(phrases('Hello שלום\n日本語です [image]'),['Hello','שלום','日本語です']);
  assert.deepEqual(phrases('123.5 km [audio]'),['123.5 km']);
});
test('use one detector and switch voices per phrase',async t=>{
  let released=false;
  globalThis.LanguageDetector={availability:async()=>'available',create:async()=>({
    detect:async s=>[{detectedLanguage:s.startsWith('Grazie')?'it':'en',confidence:.99}],
    destroy(){released=true}
  })};
  t.after(()=>delete globalThis.LanguageDetector);
  const plan=await speechPlan('Thank you. Grazie!\nתודה',new AbortController().signal);
  assert.deepEqual(plan.map(p=>p.lang),['en','it','he']);
  assert.ok(released);
});
test('neural speech only accepts an explicit loopback service without credentials',()=>{
  assert.equal(localSpeechURL('http://127.0.0.1:8000/v1/audio/speech'),'http://127.0.0.1:8000/v1/audio/speech');
  for(const url of ['https://example.com','http://localhost.example.com','http://u@localhost','file:///tmp',''])assert.equal(localSpeechURL(url),undefined);
});
