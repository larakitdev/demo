// The browser part of Larakit's example plugin. The application copies this folder to
// resources/js/larakit/plugins/stars, with the plugin's larakit.json beside it, and passes it to larakit() in
// resources/js/app.tsx:
//
//   import stars from './larakit/plugins/stars';
//   larakit({ components: import.meta.glob('./larakit/components/**/*.tsx'), plugins: [stars()] });
//
// The names are the ones in larakit.json: a column "stars" is used as stars/stars by the server.
import { useState } from 'react';
import {
  definePlugin, pluginApi, useLarakit,
  type EmptyProps, type PluginBarProps, type PluginColumnProps, type PluginFieldProps, type PluginPageProps,
  type PluginWidgetProps,
} from '@larakit/react';
import './stars.css';

const api = pluginApi('stars');

/** ★★★☆☆ for 3 of 5. */
const shown = (n: number, max: number) => '★'.repeat(n) + '☆'.repeat(Math.max(0, max - n));
/** A whole number of stars between 0 and max. */
const count = (value: unknown, max: number) => Math.min(max, Math.max(0, Math.round(Number(value) || 0)));
const most = (props: Record<string, unknown>) => (typeof props.max === 'number' ? props.max : 5);

/** The cell of a stars/stars column: `.props({"max": 5})` on the column sets how many. */
function Column({ value, props }: PluginColumnProps) {
  const max = most(props), n = count(value, max);
  return <span className="stars" role="img" aria-label={`${n} / ${max}`}>{shown(n, max)}</span>;
}

/** The input of a stars/stars field. */
function Field({ id, value, onChange, invalid, describedBy, props }: PluginFieldProps) {
  const max = most(props), n = count(value, max);
  return (
    <div className="stars-field">
      <input id={id} className="stars" type="range" min={0} max={max} step={1} value={n} aria-invalid={invalid}
        aria-describedby={describedBy} aria-valuetext={`${n} / ${max}`} onChange={(e) => onChange(e.target.value)} />
      <output htmlFor={id} aria-hidden><span className="stars">{shown(n, max)}</span> {n} / {max}</output>
    </div>
  );
}

/** The average, as the stars/average widget and the page show it. */
function Average({ data }: PluginWidgetProps) {
  const max = Number(data.max) || 5, average = Number(data.average) || 0;
  return <p className="stars stars-big">{shown(count(average, max), max)} <span>{average.toFixed(1)}</span></p>;
}

/** /{panel}/stars/ratings, and /{panel}/stars/ratings/about below it. */
function Ratings({ data, path, href, reload }: PluginPageProps) {
  const [answer, setAnswer] = useState('');
  if (path === 'about') {
    return (
      <div className="surface stars-page">
        <button type="button" className="btn" onClick={() => api('/about').then((r) => setAnswer(`Plugin: ${(r as { name: string }).name}`), (e: Error) => setAnswer(e.message))}>Who am I?</button>
        <a href={href()}>Back</a>
        <p role="status">{answer}</p>
      </div>
    );
  }
  return (
    <div className="surface stars-page">
      <Average data={data} />
      <button type="button" className="btn" onClick={reload}>Reload</button>
      <button type="button" className="btn" onClick={() => api('/thanks', { method: 'POST', body: { stars: 5 } }).then((r) => setAnswer((r as { message: string }).message), (e: Error) => setAnswer(e.message))}>Say thanks</button>
      <a href={href('about')}>About</a>
      <p role="status">{answer}</p>
    </div>
  );
}

/** A button in the topbar that opens the page. */
function Bar({ place }: PluginBarProps) {
  const { path } = useLarakit();
  return <a className="tool stars-bar" data-place={place} href={`${path}/stars/ratings`} title="Ratings" aria-label="Ratings"><span aria-hidden>★</span></a>;
}

/** A table without rows: Larakit's text, under a star. */
function Empty(props: EmptyProps) {
  return <div className="stars-empty" data-plugin="stars"><span aria-hidden>☆</span><props.Default {...props} /></div>;
}

/** The plugin, for larakit({ plugins: [stars()] }). */
export default function stars() {
  return definePlugin({
    id: 'stars',
    columns: { stars: Column },
    fields: { stars: Field },
    widgets: { average: Average },
    pages: { ratings: Ratings },
    bars: { ratings: Bar },
    parts: { empty: Empty },
  });
}
