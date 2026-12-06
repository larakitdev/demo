import type { FormProps } from '@larakit/react';

/** Every form, with how many fields have an error above it. */
export default function Form(props: FormProps) {
    const wrong = Object.keys(props.errors).length;
    return (
        <div data-app="form">
            {wrong > 0 && <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{wrong} field(s) need a look.</p>}
            <props.Default {...props} />
        </div>
    );
}
