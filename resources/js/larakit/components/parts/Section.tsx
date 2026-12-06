import type { SectionProps } from '@larakit/react';

/** Every section without a component of its own, with a violet edge. */
export default function Section(props: SectionProps) {
    return (
        <div data-app="section" className="col-span-full border-s-4 border-violet-400 ps-2">
            <props.Default {...props} />
        </div>
    );
}
