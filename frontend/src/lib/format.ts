// Match the restricted field tags in notes.FormatTag. Never inject card HTML.
const tags = /<\/?(?:b|i)>|<span style="color: ?#[a-f0-9]{6};?">|<\/span>/gi;
export function plain(text: string) {
  return text.replace(tags, '').trim();
}

export function formatted(text: string) {
  const runs = [];
  let bold = 0, italic = 0, start = 0;
  const colors: string[] = [];
  function add(end: number) {
    return { text: text.slice(start, end), bold: bold > 0, italic: italic > 0, color: colors.at(-1) };
  }
  for (const match of text.matchAll(tags)) {
    if (match.index > start) runs.push(add(match.index));
    const tag = match[0].toLowerCase();
    if (tag === '<b>') bold++;
    else if (tag === '</b>') bold = Math.max(0, bold-1);
    else if (tag === '<i>') italic++;
    else if (tag === '</i>') italic = Math.max(0, italic-1);
    else if (tag === '</span>') colors.pop();
    else colors.push(tag.match(/#[a-f0-9]{6}/)![0]);
    start = match.index + tag.length;
  }
  if (start < text.length) runs.push(add(text.length));
  return runs;
}
