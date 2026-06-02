const fs = require('fs');
let css = fs.readFileSync('src/app.css', 'utf-8');
css = css.replace('themes: false;', 'themes: dim, corporate, nord, coffee, sunset, dracula;');
fs.writeFileSync('src/app.css', css);
