import { scriptLanguage, speechLanguage, spokenText } from './practice.ts';

export function phrases(text:string) {
  const result:string[]=[];
  const clean=spokenText(text);
  const segments=typeof Intl.Segmenter==='function'
    ? new Intl.Segmenter(undefined,{granularity:'sentence'}).segment(clean)
    : clean.split('\n').map(segment=>({segment}));
  for(const {segment} of segments){
    const eastAsian=scriptLanguage(segment);
    let part='',last='';
    for(const char of segment){
      let script=scriptLanguage(char) || (/\p{Script=Latin}/u.test(char)?'latin':'');
      if(script==='zh' && (eastAsian==='ja'||eastAsian==='ko'))script=eastAsian;
      if(part && ((script && last && script!==last) || (part.length>=180 && /\s/u.test(char)))){
        if(part.trim())result.push(part.trim());
        part='';
      }
      part+=char;
      if(script)last=script;
    }
    if(part.trim())result.push(part.trim());
  }
  return result.filter(part=>/[\p{L}\p{N}]/u.test(part));
}

export async function speechPlan(text:string,signal:AbortSignal){
  const api=(globalThis as typeof globalThis & {LanguageDetector?:{
    availability():Promise<string>;
    create():Promise<{detect:(s:string)=>Promise<{detectedLanguage:string;confidence:number}[]>;destroy:()=>void}>;
  }}).LanguageDetector;
  let detector;
  const result:{lang:string;text:string}[]=[];
  try {
    try {
      if(api && await api.availability()==='available')detector=await api.create();
    }catch{ /* Script detection also works offline. */ }
    const guesses=new Map<string,string>();
    for(const part of phrases(text)){
      if(signal.aborted)break;
      let guess=guesses.get(part)??'';
      if(detector && !guesses.has(part) && guesses.size<32){
        try {
          const [match]=await detector.detect(part);
          if(match?.confidence>=.7)guess=match.detectedLanguage;
        }catch{ /* Short fragments may not classify. */ }
        guesses.set(part,guess);
      }
      const lang=speechLanguage(part,guess,navigator.language);
      result.push({lang,text:part});
    }
  } finally { detector?.destroy(); }
  return result;
}

export function localSpeechURL(raw?:string){
  if(!raw) return;
  try {
    const url=new URL(raw);
    if(['http:','https:'].includes(url.protocol) && ['127.0.0.1','[::1]','localhost'].includes(url.hostname)
      && !url.username && !url.password && !url.search && !url.hash)return url.href;
  } catch { /* Invalid configuration disables local synthesis. */ }
}
