import {copyFileSync,mkdirSync} from 'node:fs';
mkdirSync('static/ocr',{recursive:true});
copyFileSync('node_modules/@tesseract.js-data/eng/4.0.0_best_int/eng.traineddata.gz','static/ocr/eng.traineddata.gz');
