import { useState } from 'react';
import type { FieldInputProps } from '@larakit/react';

type Money = { currency: string; locale?: string; cents?: boolean };

/** An amount typed as people write it, such as 1.234,50 ₺, and kept in cents when `cents` is true. */
export default function MoneyInput(props: FieldInputProps<Money, number | string>) {
    const { currency, locale = 'tr-TR', cents } = props.data;
    const parts = new Intl.NumberFormat(locale, { style: 'currency', currency }).formatToParts(1000.5);
    const symbol = parts.find((p) => p.type === 'currency')?.value;
    const [group, decimal] = ['group', 'decimal'].map((type) => parts.find((p) => p.type === type)?.value ?? '');
    const stored = props.value === '' || props.value == null ? null : Number(props.value);
    const [typed, setTyped] = useState(stored == null ? '' : String(cents ? stored / 100 : stored).replace('.', decimal));
    return (
        <div className="flex items-center rounded-(--lk-radius) ring-1 ring-(--lk-border) focus-within:ring-2 focus-within:ring-(--lk-primary)">
            <input
                id={props.id}
                inputMode="decimal"
                value={typed}
                placeholder={`0${decimal}00`}
                aria-invalid={props.invalid}
                aria-describedby={props.describedBy}
                disabled={props.disabled}
                onChange={(e) => {
                    setTyped(e.target.value);
                    const amount = Number(e.target.value.split(group).join('').replace(decimal, '.'));
                    props.set(e.target.value === '' || Number.isNaN(amount) ? '' : cents ? Math.round(amount * 100) : amount);
                }}
                className="w-full bg-transparent px-3 py-1.5 text-right text-sm tabular-nums outline-none"
            />
            <span className="px-3 text-sm text-(--lk-muted)">{symbol}</span>
        </div>
    );
}
