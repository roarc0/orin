const fs = require('fs');
const path = require('path');

function walk(dir) {
    let results = [];
    const list = fs.readdirSync(dir);
    list.forEach(function(file) {
        file = dir + '/' + file;
        const stat = fs.statSync(file);
        if (stat && stat.isDirectory()) {
            results = results.concat(walk(file));
        } else if (file.endsWith('.svelte') || file.endsWith('.ts')) {
            results.push(file);
        }
    });
    return results;
}

function camelToKebab(str) {
    return str
        .replace(/([a-z0-9])([A-Z])/g, '$1-$2')
        .replace(/([A-Z])([A-Z])(?=[a-z])/g, '$1-$2')
        .replace(/([a-zA-Z])([0-9])/g, '$1-$2')
        .toLowerCase();
}

const files = walk('src');
for (const file of files) {
    let content = fs.readFileSync(file, 'utf8');
    const regex = /import\s+\{\s*([^}]+)\s*\}\s+from\s+['"]@lucide\/svelte['"];?/g;
    let modified = false;
    content = content.replace(regex, (match, iconsStr) => {
        modified = true;
        const icons = iconsStr.split(',').map(s => s.trim()).filter(Boolean);
        return icons.map(icon => {
            const kebab = camelToKebab(icon);
            return `import ${icon} from '@lucide/svelte/icons/${kebab}';`;
        }).join('\n');
    });
    if (modified) {
        fs.writeFileSync(file, content);
        console.log(`Rewrote ${file}`);
    }
}
