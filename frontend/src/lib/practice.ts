import { plain } from './format.ts';
import { promptParts } from './cloze.ts';

const scripts: [RegExp,string][] = [
  [/\p{Script=Hebrew}/u,'he'],[/\p{Script=Arabic}/u,'ar'],[/\p{Script=Greek}/u,'el'],
  [/\p{Script=Hiragana}|\p{Script=Katakana}/u,'ja'],[/\p{Script=Hangul}/u,'ko'],
  [/\p{Script=Han}/u,'zh'],[/\p{Script=Cyrillic}/u,'ru'],[/\p{Script=Devanagari}/u,'hi'],
  [/\p{Script=Thai}/u,'th']
];

export function scriptLanguage(text:string) {
  return scripts.find(([re])=>re.test(text))?.[1];
}

function locale(tag:string) {
  try {return new Intl.Locale(tag.replaceAll('_','-')).maximize()}
  catch {return undefined}
}

// A detector can refine the shared script (e.g. Ukrainian), but an English gloss
// must not select a Latin voice for a non-Latin term.
export function speechLanguage(text:string, guess:string, fallback:string) {
  const hint=scriptLanguage(text.split('\n')[0]);
  const detected=guess && guess!=='und' ? locale(guess) : undefined;
  if (hint && (!detected || locale(hint)?.script!==detected.script)) return hint;
  return detected?.language ?? locale(fallback)?.language ?? '';
}

export function autoVoice<T extends Pick<SpeechSynthesisVoice,'lang'|'default'|'localService'|'name'>>(voices:T[],lang:string,preferred:string) {
  if(!lang) return;
  const matches=voices.filter(v=>v.localService && locale(v.lang)?.language===lang);
  const target=locale(preferred);
  const region=target?.language===lang ? target.region : locale(lang)?.region;
  const regional=matches.filter(v=>locale(v.lang)?.region===region);
  const options=regional.length?regional:matches;
  return options.find(v=>v.default) ?? options.find(v=>/premium|enhanced/i.test(v.name)) ?? options[0];
}

export const spokenText=(s:string)=>s.replace(/\[(?:image|audio)\]/gi,' ').trim();

// Only use detection already installed in the browser.
export async function language(text:string) {
  const sample=text.split('\n')[0].trim();
  const fallback=navigator.language;
  const api=(globalThis as typeof globalThis & {LanguageDetector?:{
    availability():Promise<string>;
    create():Promise<{detect:(s:string)=>Promise<{detectedLanguage:string;confidence:number}[]>;destroy:()=>void}>;
  }}).LanguageDetector;
  try {
    if (api && await api.availability()==='available') {
      const detector=await api.create();
      try {
        const [match]=await detector.detect(sample);
        if(match?.confidence>=0.7 && match.detectedLanguage!=='und') return speechLanguage(sample,match.detectedLanguage,fallback);
      } finally { detector.destroy(); }
    }
  } catch { /* Optional on-device detection. */ }
  return speechLanguage(sample,'',fallback);
}

export function sides(front:string, back:string, active?:number) {
  const parts=promptParts(front,active);
  const cue=active ? parts.map(p=>p.hidden?' … ':p.text).join('') : front;
  const lines=/<(?:table|ul|ol)>/i.test(back)?[back]:back.split('\n');
  // Keep the text readable in Anki and leave medical parentheticals intact.
  const second=lines.findIndex((line,i)=>i>0 && line.trim()!=='');
  const marked=lines[second]?.trim().match(/^Pronunciation: *(.+)$/iu)?.[1];
  const inline=scriptLanguage(lines[0]) && lines[0].match(/\s+\(([\p{Script=Latin}\p{Mark} .’'…-]+)\)$/u);
  const reading=marked || (inline ? inline[1] : undefined);
  const first=inline && !marked ? lines[0].slice(0,inline.index) : lines[0];
  const rest=lines.slice(marked?second+1:1).join('\n').trim();
  const answer=active?parts.filter(p=>p.hidden).map(p=>plain(p.text)).join(' '):plain(first);
  const mixed=scriptLanguage(answer)!==scriptLanguage(plain(rest));
  return {cue:plain(cue),answer,reading,first,rest,spoken:reading || (rest && mixed) ? answer : plain(back)};
}

export function compare(typed:string, expected:string) {
  const split=(s:string)=>Array.from(s.normalize('NFC').trim().replace(/\s+/gu,' ').toLowerCase());
  const a=split(typed), b=split(expected);
  // Bound the comparison for long answers. Always show the full reference separately.
  if (a.length>300 || b.length>300) return null;
  const lengths=Array.from({length:a.length+1},()=>new Uint16Array(b.length+1));
  for(let i=a.length-1;i>=0;i--) for(let j=b.length-1;j>=0;j--)
    lengths[i][j]=a[i]===b[j]?1+lengths[i+1][j+1]:Math.max(lengths[i+1][j],lengths[i][j+1]);
  const runs:{kind:'same'|'extra'|'missing';text:string}[]=[];
  let i=0,j=0;
  while(i<a.length || j<b.length) {
    if(a[i]===b[j]) {runs.push({kind:'same',text:a[i++]});j++;}
    else if(i<a.length && (j===b.length || lengths[i+1][j]>=lengths[i][j+1])) runs.push({kind:'extra',text:a[i++]});
    else runs.push({kind:'missing',text:b[j++]});
  }
  return runs;
}
