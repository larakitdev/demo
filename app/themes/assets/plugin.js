// A button in the topbar that tries Larakit's theme presets in this browser.
//
// The panel draws every preset from the data-lk-preset attribute of <html>, so choosing one only sets that
// attribute. The panel sets it back to its own preset when the mode changes, so a watcher puts the choice back.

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
];
const names = presets.map(([name]) => name);
const key = 'demo:preset';
const root = document.documentElement;

const saved = () => { try { return localStorage.getItem(key); } catch { return null; } };
const save = (name) => { try { localStorage.setItem(key, name); } catch { /* private window */ } };

let chosen = names.includes(saved()) ? saved() : null;
const listeners = new Set();
const apply = () => { if (chosen && root.dataset.lkPreset !== chosen) root.dataset.lkPreset = chosen; };
new MutationObserver(apply).observe(root, { attributes: true, attributeFilter: ['data-lk-preset'] });
apply();

function choose(name) {
  chosen = name;
  save(name);
  apply();
  listeners.forEach((l) => l(name));
}

export default function ({ React, bar }) {
  const h = React.createElement;

  // Lucide's "palette" icon (ISC license).
  const icon = h('svg', { viewBox: '0 0 24 24', width: 20, height: 20, fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round', 'aria-hidden': true },
    h('path', { d: 'M12 22a1 1 0 0 1 0-20 10 9 0 0 1 10 9 5 5 0 0 1-5 5h-2.25a1.75 1.75 0 0 0-1.4 2.8l.3.4a1.75 1.75 0 0 1-1.4 2.8z' }),
    h('circle', { cx: 13.5, cy: 6.5, r: 0.5, fill: 'currentColor' }),
    h('circle', { cx: 17.5, cy: 10.5, r: 0.5, fill: 'currentColor' }),
    h('circle', { cx: 6.5, cy: 12.5, r: 0.5, fill: 'currentColor' }),
    h('circle', { cx: 8.5, cy: 7.5, r: 0.5, fill: 'currentColor' }));

  bar('picker', ({ place }) => {
    const [current, setCurrent] = React.useState(chosen ?? root.dataset.lkPreset ?? 'ink');
    const [open, setOpen] = React.useState(false);
    const button = React.useRef(null), menu = React.useRef(null);
    React.useEffect(() => { listeners.add(setCurrent); return () => listeners.delete(setCurrent); }, []);

    // Under the button in the topbar; above it at the bottom of the side menu.
    const place_ = () => {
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

    return h(React.Fragment, null,
      h('button', {
        ref: button, type: 'button', className: 'tool', title: 'Theme', 'aria-label': 'Theme',
        'aria-expanded': open, 'aria-controls': 'themes-menu', popoverTarget: 'themes-menu',
      }, icon),
      h('div', {
        ref: menu, id: 'themes-menu', popover: 'auto', className: 'surface menu border themes-menu',
        onBeforeToggle: (e) => { if (e.newState === 'open') place_(); },
        onToggle: (e) => setOpen(e.newState === 'open'),
      },
        h('p', { className: 'themes-title' }, 'Theme'),
        h('ul', null, presets.map(([name, primary, accent]) => h('li', { key: name },
          h('button', {
            type: 'button', className: 'menu-item themes-item', 'aria-pressed': current === name,
            onClick: () => { choose(name); menu.current?.hidePopover(); },
          },
            h('span', { className: 'themes-swatch', 'aria-hidden': true, style: { background: `linear-gradient(135deg, ${primary} 50%, ${accent} 50%)` } }),
            h('span', { className: 'themes-name' }, name),
            current === name && h('span', { className: 'themes-check', 'aria-hidden': true }, '✓')))))));
  });
}
