const fs = require('fs');

// 1. Update +layout.svelte to include lightbulb and theme toggle (if not there)
let layout = fs.readFileSync('src/routes/+layout.svelte', 'utf8');
layout = layout.replace(/<Brain/g, '<Lightbulb');
layout = layout.replace(/Brain from '@lucide\/svelte\/icons\/brain'/g, "Lightbulb from '@lucide/svelte/icons/lightbulb'");
fs.writeFileSync('src/routes/+layout.svelte', layout);

// 2. Add amber theme to app.css
let css = fs.readFileSync('src/app.css', 'utf8');
if (!css.includes('name: "amber"')) {
    css += `
@plugin "daisyui/theme" {
  name: "amber";
  default: false;
  prefersdark: false;
  color-scheme: "light";
  --color-base-100: oklch(99% 0.01 75);
  --color-base-200: oklch(96% 0.02 75);
  --color-base-300: oklch(88% 0.03 75);
  --color-base-content: oklch(24% 0.05 75);
  --color-primary: oklch(70% 0.17 75);
  --color-primary-content: oklch(20% 0.05 75);
  --color-secondary: oklch(65% 0.15 45);
  --color-secondary-content: oklch(98% 0.01 45);
  --color-accent: oklch(61% 0.18 302);
  --radius-selector: 0.5rem;
  --radius-field: 0.5rem;
  --radius-box: 0.5rem;
}
`;
    fs.writeFileSync('src/app.css', css);
}

// 3. DeckCard.svelte: replace "Study" with "Manage"
let deckCard = fs.readFileSync('src/lib/components/DeckCard.svelte', 'utf8');
deckCard = deckCard.replace(/href="\/review\?deck=\{deck.id\}"[^>]*>[^<]*<Play[^>]*>[^<]*Study/g, 'href="/decks/{deck.id}" aria-label="Manage {deck.name}">\n        <MoreVertical size={16} />\n        Manage');
deckCard = deckCard.replace(/Play/g, 'MoreVertical');
fs.writeFileSync('src/lib/components/DeckCard.svelte', deckCard);

console.log("Patched files directly.");
