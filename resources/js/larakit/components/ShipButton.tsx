import type { ActionButtonProps } from '@larakit/react';

/** The "Mark as shipped" button of a row, with an icon. */
export default function ShipButton(props: ActionButtonProps<{ icon: string }>) {
    return (
        <button
            type="button"
            data-key={props.partKey}
            onClick={props.run}
            className="inline-flex items-center gap-1.5 rounded-full bg-indigo-600 px-3 py-1 text-xs font-medium text-white hover:bg-indigo-500"
        >
            <span aria-hidden>{props.data.icon}</span>
            {props.action.label}
        </button>
    );
}
