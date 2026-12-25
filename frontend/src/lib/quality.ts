import { plain } from './format.ts';
import { promptParts } from './cloze.ts';

const words = (s:string) => plain(s).normalize('NFKC').toLowerCase().replace(/[^\p{L}\p{M}\p{N}]+/gu, ' ').trim();

export function concern(front:string, back:string, cloze:boolean) {
  const parts = promptParts(front);
  const blanks = parts.filter(p => p.hidden);
  const cue = plain(cloze ? parts.map(p=>p.hidden ? p.hint||'' : p.text).join(' ') : front);
  const answer = words(cloze ? blanks[0]?.text ?? '' : back.split('\n')[0]);
  if (!cue || !plain(back) || cloze && (blanks.length!==1 || !answer)) return 'Incomplete card';
  if (answer && (' '+words(cue)+' ').includes(' '+answer+' ')) return 'Answer in question';
  if (!cloze && /(?:→|->|⇒)\s*\S/.test(cue)) return 'Possible answer leak';
  if ((cue.match(/[?？؟]+/gu)?.length ?? 0)>1 || cue.length>240 || plain(back).length>600) return 'Multiple ideas';
  if (/^(what is (it|this|that)|why|how|explain|who is (he|she)|when|where)$/i.test(words(cue))) return 'Unclear reference';
  return '';
}
