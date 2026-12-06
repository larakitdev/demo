import type { TopbarProps } from '@larakit/react';

/** The bar above the page, with the page's title at its start. */
export default function Topbar(props: TopbarProps) {
    return (
        <div data-app="topbar" className="relative">
            <span className="absolute top-1/2 left-4 -translate-y-1/2 text-xs text-violet-600 sm:left-8">Demo · {props.title}</span>
            <props.Default {...props} />
        </div>
    );
}
