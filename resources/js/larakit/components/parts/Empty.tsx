import type { EmptyProps } from '@larakit/react';

/** A table without rows: a picture and Larakit's text. */
export default function Empty(props: EmptyProps) {
    return (
        <div data-app="empty" className="flex flex-col items-center gap-2">
            <span className="text-3xl" aria-hidden>🗂️</span>
            <props.Default {...props} />
        </div>
    );
}
