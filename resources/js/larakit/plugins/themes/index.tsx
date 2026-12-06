// The browser part of the themes plugin: a button in the topbar that tries Larakit's theme presets in this browser.
// The application copies this folder to resources/js/larakit/plugins/themes, with larakit.json beside it, and passes
// it to larakit() in resources/js/app.tsx.
//
// The panel draws every preset from the data-lk-preset attribute of <html>, so choosing one only sets that attribute.
// The panel sets it back to its own preset when the mode changes, so a watcher puts the choice back. Nothing here
// touches the browser before the button is drawn in it, so the page also draws on the server.
import { useEffect, useRef, useState } from 'react';
import { definePlugin, type PluginBarProps } from '@larakit/react';
import './themes.css';

const presets = [
  // Name, then its primary and accent colors in light mode, for the swatch.
  ['ink', '#18181b', '#22b573'],
  ['petrol', '#0f766e', '#ccfbf1'],
  ['cobalt', '#1d4ed8', '#dbeafe'],
  ['savanna', '#c2410c', '#ffedd5'],
  ['ocean', '#0369a1', '#e0f2fe'],
  ['forest', '#15803d', '#dcfce7'],
  ['mono', '#18181b', '#e4e4e7'],
  ['contrast', '#0000c8', '#ffff8a'],
] as const;
const names: string[] = presets.map(([name]) => name);
const key = 'demo:preset';

const saved = () => { try { return localStorage.getItem(key); } catch { return null; } };
const save = (name: string) => { try { localStorage.setItem(key, name); } catch { /* private window */ } };

let chosen: string | null = null;
let watching = false;
const listeners = new Set<(name: string) => void>();
const apply = () => {
  const root = document.documentElement;
  if (chosen && root.dataset.lkPreset !== chosen) root.dataset.lkPreset = chosen;
};

// Called once the button is drawn in a browser: takes the saved choice and keeps it on <html>.
function watch() {
  if (watching) return;
  watching = true;
  const was = saved();
  chosen = was && names.includes(was) ? was : null;
  new MutationObserver(apply).observe(document.documentElement, { attributes: true, attributeFilter: ['data-lk-preset'] });
  apply();
}

function choose(name: string) {
  chosen = name;
  save(name);
  apply();
  listeners.forEach((l) => l(name));
}

// Lucide's "palette" icon (ISC license).
const icon = (
  <svg viewBox="0 0 24 24" width={20} height={20} fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" aria-hidden>
    <path d="M12 22a1 1 0 0 1 0-20 10 9 0 0 1 10 9 5 5 0 0 1-5 5h-2.25a1.75 1.75 0 0 0-1.4 2.8l.3.4a1.75 1.75 0 0 1-1.4 2.8z" />
    <circle cx={13.5} cy={6.5} r={0.5} fill="currentColor" />
    <circle cx={17.5} cy={10.5} r={0.5} fill="currentColor" />
    <circle cx={6.5} cy={12.5} r={0.5} fill="currentColor" />
    <circle cx={8.5} cy={7.5} r={0.5} fill="currentColor" />
  </svg>
);

function Picker({ place }: PluginBarProps) {
  const [current, setCurrent] = useState('');
  const [open, setOpen] = useState(false);
  const button = useRef<HTMLButtonElement>(null), menu = useRef<HTMLDivElement>(null);
  const id = `themes-menu-${place}`;
  useEffect(() => {
    watch();
    setCurrent(chosen ?? document.documentElement.dataset.lkPreset ?? 'ink');
    listeners.add(setCurrent);
    return () => { listeners.delete(setCurrent); };
  }, []);

  // Under the button in the topbar; above it at the bottom of the side menu.
  const position = () => {
    const at = button.current?.getBoundingClientRect();
    if (!at || !menu.current) return;
    const width = 200, up = place === 'side';
    Object.assign(menu.current.style, {
      top: up ? 'auto' : at.bottom + 6 + 'px',
      bottom: up ? innerHeight - at.top + 6 + 'px' : 'auto',
      left: Math.max(16, Math.min(at.right - width, innerWidth - width - 16)) + 'px',
      width: width + 'px',
    });
  };

  return (
    <>
      <button ref={button} type="button" className="tool" title="Theme" aria-label="Theme" aria-expanded={open}
        aria-controls={id} popoverTarget={id}>{icon}</button>
      <div ref={menu} id={id} popover="auto" className="surface menu border themes-menu"
        onBeforeToggle={(e) => { if ((e as unknown as ToggleEvent).newState === 'open') position(); }}
        onToggle={(e) => setOpen((e as unknown as ToggleEvent).newState === 'open')}>
        <p className="themes-title">Theme</p>
        <ul>
          {presets.map(([name, primary, accent]) => (
            <li key={name}>
              <button type="button" className="menu-item themes-item" aria-pressed={current === name}
                onClick={() => { choose(name); menu.current?.hidePopover(); }}>
                <span className="themes-swatch" aria-hidden style={{ background: `linear-gradient(135deg, ${primary} 50%, ${accent} 50%)` }} />
                <span className="themes-name">{name}</span>
                {current === name && <span className="themes-check" aria-hidden>✓</span>}
              </button>
            </li>
          ))}
        </ul>
      </div>
    </>
  );
}

export default function themes() {
  return definePlugin({ id: 'themes', bars: { picker: Picker } });
}
