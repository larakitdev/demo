import type { ButtonProps } from '@larakit/react';

/** Every button, with rounded ends. */
export default function Button(props: ButtonProps) {
    return <props.Default {...props} data-app="button" className={(props.className ?? '') + ' rounded-full!'} />;
}
