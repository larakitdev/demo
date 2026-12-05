import type { ColumnCellProps } from '@larakit/react';

/** The order's status: an icon before Larakit's own badge. */
export default function OrderStatus(props: ColumnCellProps<{ icons: Record<string, string> }, string>) {
    return (
        <span className="inline-flex items-center gap-1.5">
            <span aria-hidden>{props.data.icons[props.value]}</span>
            <props.Default {...props} />
        </span>
    );
}
