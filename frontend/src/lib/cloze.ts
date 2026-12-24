const marker = /\{\{c([1-9]\d{0,8})::([^{}]*?)(?:::([^{}]*))?\}\}/g;

export function clozeIds(text: string) {
  const matches = [...text.matchAll(marker)];
  if (matches.length !== text.split('{{c').length - 1 || matches.some(m => !m[2].trim())) return [];
  return [...new Set(matches.map(m => Number(m[1])))].sort((a, b) => a - b);
}

export function promptParts(text: string, active?: number) {
  const parts: { text: string; hidden?: boolean; hint?: string }[] = [];
  let start = 0;
  for (const match of text.matchAll(marker)) {
    parts.push({ text: text.slice(start, match.index) });
    parts.push({ text: match[2], hidden: active === undefined || Number(match[1]) === active, hint: match[3] });
    start = match.index + match[0].length;
  }
  parts.push({ text: text.slice(start) });
  return parts;
}
