import { plain } from './format.ts';

type Candidate = {
  cardTypeId:string;
  fields:Record<string,string>;
  reviewCount:number;
  suspended:boolean;
};

export function duplicateSets<T extends Candidate>(notes:T[]) {
  const groups=new Map<string,T[]>();
  for (const n of notes) {
    const {front,back}=n.fields;
    if(n.fields.orin_layout || n.cardTypeId!=='basic' || !front || !back || /<(?:img|audio) |\{\{c/i.test(front+back)) continue;
    const key=plain(front).normalize('NFC').toLowerCase().replace(/\s+/gu,' ').replace(/[?？؟.!]+$/u,'').trim();
    if(!key) continue;
    const group=groups.get(key)??[];
    group.push(n);
    groups.set(key,group);
  }
  return [...groups.values()].filter(g=>g.length>1).map(g=>g.sort((a,b)=>
    Number(a.suspended)-Number(b.suspended) || b.reviewCount-a.reviewCount));
}

export function combinedBack(notes:Candidate[]) {
  const answers=new Map<string,string>();
  for (const {fields:{back}} of notes) {
    const key=plain(back).replace(/\s+/gu,' ');
    if(!answers.has(key)) answers.set(key,back);
  }
  return [...answers.values()].join('\n');
}
