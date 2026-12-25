import test from 'node:test';
import assert from 'node:assert/strict';
import { formatted, plain, fieldHTML } from '../src/lib/format.ts';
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

test('rich fields admit only fixed markup and local raster data',()=>{
  const text='<table><tr><td>A</td></tr></table><img src="data:image/png;base64,AAAA">';
  assert.equal(fieldHTML(text),text);
  assert.equal(plain(text),'A    [image]');
  for(const unsafe of ['<script>x</script>', '<img src="https://example.org/a">','<img src="data:image/png;base64,AAAA" onload="bad()">','<td onclick="bad()">','<svg>']) {
    assert.ok(!fieldHTML(unsafe).includes('<'));
  }
});

test('Anki audio allows only local controls with supported data',()=>{
  const audio='<audio controls src="data:audio/wav;base64,UklGRi4uLi5XQVZFZm10IA=="></audio>';
  assert.equal(fieldHTML(audio),audio);
  for (const unsafe of [audio.replace('controls','autoplay'),audio.replace('data:audio/wav','https://example.org/a'),audio.replace('controls','controls onplay="bad()"')]) {
    assert.ok(!fieldHTML(unsafe).includes('<audio'));
  }
});
