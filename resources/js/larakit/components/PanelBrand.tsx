import type { BrandProps } from '@larakit/react';

/** The panel's logo at the top of the menu, with the shop's line under it. */
export default function PanelBrand(props: BrandProps) {
    return (
        <div>
            <props.Default {...props} />
            <p className="-mt-5 mb-6 px-2 text-xs text-(--lk-muted)">A small coffee shop</p>
        </div>
    );
}
