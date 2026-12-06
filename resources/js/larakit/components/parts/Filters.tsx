import type { FiltersProps } from '@larakit/react';

/** The filters in a box with a heading, and a button that clears them. */
export default function Filters({ filters, values, set, Filter }: FiltersProps) {
    const chosen = filters.filter((f) => values[f.key] !== undefined && values[f.key] !== '');
    return (
        <fieldset data-app="filters" className="flex flex-wrap items-end gap-3 rounded-md border border-dashed border-violet-300 px-3 pt-1 pb-2">
            <legend className="px-1 text-xs text-violet-600">Filters</legend>
            {filters.map((f) => <Filter key={f.key} filter={f} />)}
            {chosen.length > 0 && (
                <button type="button" className="text-xs text-violet-600 underline" onClick={() => chosen.forEach((f) => set(f.key, ''))}>Clear</button>
            )}
        </fieldset>
    );
}
