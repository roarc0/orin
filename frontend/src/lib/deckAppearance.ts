import type { Component } from 'svelte';
import Layers from '@lucide/svelte/icons/layers';
import BookOpen from '@lucide/svelte/icons/book-open';
import Brain from '@lucide/svelte/icons/brain';
import Languages from '@lucide/svelte/icons/languages';
import Globe from '@lucide/svelte/icons/globe';
import FlaskConical from '@lucide/svelte/icons/flask-conical';
import Calculator from '@lucide/svelte/icons/calculator';
import Code from '@lucide/svelte/icons/code';
import Palette from '@lucide/svelte/icons/palette';
import Landmark from '@lucide/svelte/icons/landmark';
import HeartPulse from '@lucide/svelte/icons/heart-pulse';
import Scale from '@lucide/svelte/icons/scale';
import Briefcase from '@lucide/svelte/icons/briefcase';
import GraduationCap from '@lucide/svelte/icons/graduation-cap';
import Lightbulb from '@lucide/svelte/icons/lightbulb';
import Sprout from '@lucide/svelte/icons/sprout';
import Plane from '@lucide/svelte/icons/plane';

// Keep in sync with the allowlists in backend/internal/decks/service.go.
export const deckColors = ['', 'primary', 'secondary', 'accent', 'info', 'success', 'warning', 'error'] as const;

export const deckIcons: Record<string, Component<{ size?: number }>> = {
  layers: Layers,
  'book-open': BookOpen,
  brain: Brain,
  languages: Languages,
  globe: Globe,
  'flask-conical': FlaskConical,
  calculator: Calculator,
  code: Code,
  palette: Palette,
  landmark: Landmark,
  'heart-pulse': HeartPulse,
  scale: Scale,
  briefcase: Briefcase,
  'graduation-cap': GraduationCap,
  lightbulb: Lightbulb,
  sprout: Sprout,
  plane: Plane,
};

export function deckIcon(name: string) {
  return deckIcons[name] ?? Layers;
}

/** Inline style for a deck's icon chip; the theme variable keeps colors right in every theme. */
export function deckTint(color: string) {
  if (!color) return '';
  return `color: var(--color-${color}); background: color-mix(in oklch, var(--color-${color}) 14%, transparent);`;
}
