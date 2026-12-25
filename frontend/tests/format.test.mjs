import test from 'node:test';
import assert from 'node:assert/strict';
import { formatted, plain } from '../src/lib/format.ts';
import { question } from '../src/lib/duplicates.ts';

test('Anki formatting is visual only, unsupported HTML stays text',()=>{
  const text='<b>one <i>two</i></b><span style="color:#3975ce">three</span><img onerror=alert(1)>';
  const runs=formatted(text);
  assert.equal(runs[1].italic && runs[1].bold,true);
  assert.equal(runs[2].color,'#3975ce');
  assert.equal(runs[3].color,undefined);
  assert.equal(plain(text),'one twothree<img onerror=alert(1)>');
  assert.equal(question({front:'<b>Bonjour</b>',back:''}).key,'bonjour');
});
