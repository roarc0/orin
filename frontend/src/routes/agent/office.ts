import {Unzip,UnzipInflate} from 'fflate';

export async function office(file:File){
  const slide=/\.pptx$/i.test(file.name);
  const pages=new Map<number,string>();
  let total=0;
  const archive=new Unzip(entry=>{
    const match=slide?/^ppt\/slides\/slide([0-9]+)\.xml$/.exec(entry.name):/^word\/document\.xml$/.exec(entry.name);
    if(!match)return;
    const decoder=new TextDecoder();
    let xml='';
    entry.ondata=(error,data,end)=>{
      if(error)throw error;
      total+=data.length;
      if(total>8*1024*1024)throw Error('Choose a smaller document.');
      xml+=decoder.decode(data,{stream:!end});
      if(!end)return;
      if(/<!DOCTYPE/i.test(xml))throw Error('Document type declarations are unsupported.');
      const doc=new DOMParser().parseFromString(xml,'application/xml');
      if(doc.querySelector('parsererror'))throw Error('Invalid document.');
      const paragraphs=Array.from(doc.getElementsByTagNameNS('*','p'),p=>
        Array.from(p.getElementsByTagNameNS('*','t'),t=>t.textContent).join(''));
      pages.set(Number(match[1]||0),paragraphs.join('\n'));
    };
    entry.start();
  });
  archive.register(UnzipInflate);
  const bytes=new Uint8Array(await file.arrayBuffer());
  for(let i=0;i<bytes.length;i+=4096)archive.push(bytes.subarray(i,i+4096),i+4096>=bytes.length);
  return [...pages].sort(([a],[b])=>a-b).map(([,s])=>s).join('\f');
}
