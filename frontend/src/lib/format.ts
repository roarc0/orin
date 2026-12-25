// Match the restricted field tags in notes.FormatTag. Only these exact tokens may pass through to the editor and display.
const tags = /<\/?(?:b|i)>|<span style="color: ?#[a-f0-9]{6};?">|<\/span>/gi;
const blocks = /<\/?(?:ul|ol|li|table|thead|tbody|tr|th|td)>/gi;
const images = /<img src="data:image\/(?:jpeg|png|webp);base64,[a-z0-9+/]+=*">/gi;
const sounds = /<audio controls src="data:audio\/(?:mpeg|wav|ogg);base64,[a-z0-9+/]+=*"><\/audio>/gi;
const tokens = new RegExp([tags.source,blocks.source,images.source,sounds.source].join('|'),'gi');
export const rich = (text:string) => /<(?:ul|ol|table|audio |img )|\\[(\[]/i.test(text);
export function fieldHTML(text:string) {
  let html = '', start = 0;
  const escape = (s:string) => s.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('\n','<br>');
  for (const match of text.matchAll(tokens)) {
    html += escape(text.slice(start,match.index)) + match[0];
    start = match.index + match[0].length;
  }
  return html + escape(text.slice(start));
}

export function plain(text: string) {
  return text.replace(sounds,' [audio] ').replace(images,' [image] ').replace(blocks,' ').replace(tags, '').trim();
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
