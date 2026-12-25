export type Field={key:string;label:string;cue?:boolean;lang?:string;size?:number;bold?:boolean;align?:'center'|'start'|'end';color?:string};
export type Layout={name:string;fields:Field[];reverse?:boolean;listen?:boolean};
export function preset(name:string,...labels:string[]):Layout{
  return {name,fields:labels.map((label,i)=>({label,key:i===0?'front':i===1?'back':'x'+i,cue:i===0,bold:i===0,size:i===0?28:i===1?23:17}))};
}
export const presets=[
  preset('Vocabulary','Word','Translation','Pronunciation','Example'),
  preset('Medicine','Condition','Diagnosis','Symptoms','Treatment'),
  preset('General','Question','Answer','Explanation','Source')
];
export function validLayout(l:Layout){
  if(!l || typeof l.name!=='string' || !l.name.trim() || l.name.length>40 || !Array.isArray(l.fields) || l.fields.length>24)return false;
  const keys=new Set<string>(),labels=new Set(['frontside']);
  for(const f of l.fields){
    if(!f || typeof f.label!=='string' || !f.label.trim() || f.label.length>40 || /^[#^!\/]|[{}<>:\r\n\0]/.test(f.label) ||
      typeof f.key!=='string' || !/^(front|back|x\d{1,3})$/.test(f.key) || keys.has(f.key) || labels.has(f.label.trim().toLowerCase()) ||
      f.key==='front' && !f.cue || f.key==='back' && f.cue ||
      f.color && !/^#[a-f0-9]{6}$/i.test(f.color) || f.size!=null && (!Number.isInteger(f.size)||f.size<12||f.size>48) ||
      f.align && !['start','center','end'].includes(f.align) || f.lang && !/^[a-z]{2,3}(-[a-z0-9]{2,8})*$/i.test(f.lang))return false;
    keys.add(f.key);labels.add(f.label.trim().toLowerCase());
  }
  return keys.has('front')&&keys.has('back');
}
export function layoutOf(raw?:string):Layout|undefined{
  if(raw)try{const l=JSON.parse(raw);if(validLayout(l))return l}catch{}
}
export function library(payload?:string):Layout[]{
  try{const items=JSON.parse(payload||'{}').items;if(Array.isArray(items))return items.filter(validLayout)}catch{}
  return [];
}
export function visibleFields(l:Layout,direction:string,revealed:boolean){
  if(direction==='listen')return revealed?[...l.fields.filter(f=>f.key==='back'),...l.fields.filter(f=>f.key!=='back')]:[];
  if(direction==='reverse')return l.fields.filter(f=>revealed?f.key!=='back':f.key==='back');
  return l.fields.filter(f=>!!f.cue!==revealed);
}
export function directions(l:Layout){
  return ['front',...(l.reverse?['reverse']:[]),...(l.listen?['listen']:[])];
}
