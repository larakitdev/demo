import type { NavProps } from '@larakit/react';
import { Link } from '@inertiajs/react';

/** The menu with a dot before the screen that is open, drawn by the demo. */
export default function Nav({ items }: NavProps) {
    return (
        <nav data-app="nav">
            <ul className="space-y-0.5">
                {items.map((item) => (
                    <li key={item.name}>
                        <Link href={item.href} aria-current={item.current ? 'page' : undefined}
                            className={'flex items-center gap-2 rounded-md px-2 py-1.5 text-sm ' + (item.current ? 'bg-violet-50 font-medium text-violet-700 dark:bg-violet-500/10 dark:text-violet-300' : 'text-(--lk-muted) hover:bg-black/5')}>
                            <span className={'size-1.5 rounded-full ' + (item.current ? 'bg-violet-500' : 'bg-transparent')} />
                            {item.label}
                            {item.group && <span className="ms-auto text-[10px] uppercase opacity-50">{item.group}</span>}
                        </Link>
                    </li>
                ))}
            </ul>
        </nav>
    );
}
