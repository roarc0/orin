import {createWorker,OEM} from 'tesseract.js';
import workerPath from 'tesseract.js/dist/worker.min.js?url';
import corePath from 'tesseract.js-core/tesseract-core-lstm.wasm.js?url';

export function localOCR(){
  return createWorker('eng',OEM.LSTM_ONLY,{workerPath,corePath,langPath:location.origin+'/ocr',cacheMethod:'none',workerBlobURL:false});
}
