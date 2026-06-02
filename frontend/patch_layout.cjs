const fs = require('fs');
let layout = fs.readFileSync('src/routes/+layout.svelte', 'utf8');
layout = layout.replace(/<BookOpen/g, '<Lightbulb');
layout = layout.replace(/BookOpen from '@lucide\/svelte\/icons\/book-open'/g, "Lightbulb from '@lucide/svelte/icons/lightbulb'");
fs.writeFileSync('src/routes/+layout.svelte', layout);
