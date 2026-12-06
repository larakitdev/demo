import type { PaginationProps } from '@larakit/react';

/** The pages as numbered buttons, drawn by the demo. */
export default function Pagination({ page, lastPage, total, go }: PaginationProps) {
    const pages = Array.from({ length: Math.max(lastPage, 1) }, (_, i) => i + 1).filter((n) => n === 1 || n === lastPage || Math.abs(n - page) <= 2);
    return (
        <footer data-app="pagination" className="flex items-center justify-between text-sm">
            <span className="text-(--lk-muted)">{total} in all</span>
            <div className="flex gap-1">
                {pages.map((n) => (
                    <button key={n} type="button" aria-current={n === page ? 'page' : undefined} onClick={() => go(n)}
                        className={'size-8 rounded-md ' + (n === page ? 'bg-violet-600 text-white' : 'ring-1 ring-(--lk-border)')}>{n}</button>
                ))}
            </div>
        </footer>
    );
}
