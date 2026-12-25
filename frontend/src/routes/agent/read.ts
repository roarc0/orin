export type Material = { name: string; text: string };
export const limit = 240000;

export async function readFile(file: File, progress: (text: string) => void): Promise<Material> {
  const name = file.name;
  if (file.size > 20 * 1024 * 1024) throw Error(name + ' exceeds 20 MB.');
  let text = '';
  if (/\.pdf$/i.test(name)) {
    const pdf = await import('pdfjs-dist');
    pdf.GlobalWorkerOptions.workerSrc = (await import('pdfjs-dist/build/pdf.worker.min.mjs?url')).default;
    const task = pdf.getDocument({ data: await file.arrayBuffer() });
    try {
      const doc = await task.promise;
      for (let i = 1; i <= doc.numPages; i++) {
        progress(name + ' · page ' + i + ' of ' + doc.numPages);
        const page = await doc.getPage(i);
        const content = await page.getTextContent();
        if (i>1) text+='\f';
        text += content.items.map(item => 'str' in item ? item.str + (item.hasEOL ? '\n' : ' ') : '').join('') + '\n';
        page.cleanup();
        if (text.length > limit) break;
      }
    } catch {
      throw Error('Could not read ' + name + '. Try an unlocked PDF or paste the text.');
    } finally {
      await task.destroy();
    }
  } else if (/\.(txt|md|csv)$/i.test(name)) {
    text = await file.text();
  } else {
    throw Error('Choose a PDF, TXT, Markdown or CSV file.');
  }
  if (!/\.pdf$/i.test(name)) text = text.trim();
  if (!text.trim() || text.includes('\x00')) throw Error('No readable text in ' + name + '. Scans need OCR first.');
  if (text.length > limit) throw Error('Choose a shorter excerpt of ' + name + '.');
  return { name, text };
}
