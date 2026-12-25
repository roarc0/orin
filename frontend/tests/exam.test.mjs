import test from 'node:test';
import assert from 'node:assert/strict';
import { pace } from '../src/lib/exam.ts';

test('daily pace counts introductions once, includes all due reviews and budgets for misses',()=>{
  const deck={dueCount:20,newCount:16,heldCount:0,newLimit:-1};
  const day={daysAgo:0,missed:4,reviews:4,introduced:4};
  const result=pace(deck,[day],'2026-03-28','2026-03-30');
  assert.equal(result.remaining,2);
  assert.equal(result.fresh,6);
  assert.equal(result.count,10);
  assert.equal(result.minutes,5);
  assert.equal(pace(deck,[{...day,missed:0}],'2026-03-28','2026-03-30').minutes,3);
});
test('held cards inform a deadline warning without bypassing limits',()=>{
  const result=pace({dueCount:2,newCount:2,heldCount:10,newLimit:2},[],'2026-12-25','2026-12-25');
  assert.equal(result.count,2);
  assert.equal(result.blocked,true);
});
