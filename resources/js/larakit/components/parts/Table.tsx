import type { TableProps } from '@larakit/react';

/** Every table, zebra-striped and with the number of rows above it. */
export default function Table(props: TableProps) {
    return (
        <div data-app="table" className="[&_tbody_tr:nth-child(even)]:bg-violet-500/5">
            <p className="mb-1 text-xs text-(--lk-muted)">{props.rows.length} rows on this page</p>
            <props.Default {...props} />
        </div>
    );
}
