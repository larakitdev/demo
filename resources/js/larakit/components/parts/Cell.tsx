import type { CellProps } from '@larakit/react';

/** Every cell without a component of its own: an empty one says so. */
export default function Cell(props: CellProps) {
    if (props.value === null || props.value === undefined || props.value === '') {
        return <span data-app="cell" className="text-xs text-(--lk-muted) italic">empty</span>;
    }
    return <props.Default {...props} />;
}
