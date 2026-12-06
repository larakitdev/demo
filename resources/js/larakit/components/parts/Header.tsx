import type { HeaderProps } from '@larakit/react';

/** The heading of a screen, with a line under it. */
export default function Header(props: HeaderProps) {
    return (
        <div data-app="header" className="border-b-2 border-violet-200 pb-3">
            <props.Default {...props} />
        </div>
    );
}
