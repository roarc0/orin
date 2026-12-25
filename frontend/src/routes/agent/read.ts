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
    let worker:import('tesseract.js').Worker|undefined;
    try {
      const doc = await task.promise;
      for (let i = 1; i <= doc.numPages; i++) {
        progress(name + ' · page ' + i + ' of ' + doc.numPages);
        const page = await doc.getPage(i);
        const content = await page.getTextContent();
        if (i>1) text+='\f';
        const line=content.items.map(item => 'str' in item ? item.str + (item.hasEOL ? '\n' : ' ') : '').join('') + '\n';
        if(line.trim())text+=line;
        else{
          progress(name+' · English OCR · page '+i+' of '+doc.numPages);
          worker??=await (await import('./ocr.ts')).localOCR();
          const base=page.getViewport({scale:1});
          const viewport=page.getViewport({scale:Math.min(3,2400/Math.max(base.width,base.height))});
          const canvas=document.createElement('canvas');
          canvas.width=Math.ceil(viewport.width);
          canvas.height=Math.ceil(viewport.height);
          await page.render({canvas,viewport}).promise;
          text+=(await worker.recognize(canvas)).data.text;
          canvas.width=0;
        }
        page.cleanup();
        if (text.length > limit) break;
      }
    } catch {
      throw Error('Could not read ' + name + '. Try an unlocked PDF or paste the text.');
    } finally {
      await worker?.terminate();
      await task.destroy();
    }
  } else if (/\.(docx|pptx)$/i.test(name)) {
    text=await (await import('./office.ts')).office(file);
  } else if (/\.(png|jpe?g)$/i.test(name)){
    progress(name+' · English OCR');
    const worker=await (await import('./ocr.ts')).localOCR();
    try{text=(await worker.recognize(file)).data.text}finally{await worker.terminate()}
  } else if (/\.(txt|md|csv)$/i.test(name)) {
    text = await file.text();
  } else {
    throw Error('Choose a PDF, DOCX, PPTX, image, TXT, Markdown or CSV file.');
  }
  if (!/\.pdf$/i.test(name)) text = text.trim();
  if (!text.trim() || text.includes('\x00')) throw Error('No readable text in ' + name + '. Try a clearer English scan or paste the text.');
  if (text.length > limit) throw Error('Choose a shorter excerpt of ' + name + '.');
  return { name, text };
}
