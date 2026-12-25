import test from 'node:test';
import assert from 'node:assert/strict';
import { concern } from '../src/lib/quality.ts';

test('screen the visible question across scripts, preserving intentional blanks', () => {
  assert.equal(concern('Name <b>Rome</b>?','Rome\nCapital',false),'Answer in question');
  assert.equal(concern('hello → שלום','greeting',false),'Possible answer leak');
  assert.equal(concern('Where is Paris? Who lives there?', 'France',false),'Multiple ideas');
  assert.equal(concern('What is it?', 'A city',false),'Unclear reference');
  assert.equal(concern('The capital is {{c1::Rome}}.', 'Italy',true),'');
  assert.equal(concern('The capital is {{c1::Rome::Rome}}.', 'Italy',true),'Answer in question');
  assert.equal(concern('What is the capital?', 'cap',false),'');
});
