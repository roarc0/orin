import test from 'node:test';
import assert from 'node:assert/strict';
import { summarize } from '../src/lib/studyStats.ts';

test('daily totals and weighted retention cover the last 30 local dates',()=>{
  const days = [0,0,1,3,29,30].map(daysAgo=>({daysAgo, reviews:2, missed:0}));
  days[2].missed=1;
  const s = summarize(days);
  assert.deepEqual([s.total,s.today,s.streak,s.retention],[10,4,2,'90%']);
  assert.equal(summarize(days.slice(2)).streak,1);
  assert.equal(summarize([]).retention,'—');
});
