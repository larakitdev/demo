import { Section, type SectionProps } from '@larakit/react';

/** The Order section of the order form, with a picture and the shop's name next to its heading. */
export default function OrderSection(props: SectionProps<{ image: string }>) {
    return (
        <Section
            {...props}
            heading={
                <span className="flex items-center gap-2">
                    <span className="flex flex-col items-center gap-0.5">
                        <img src={props.data.image} alt="" className="size-6 rounded" />
                        <b className="text-xs leading-none">babapro</b>
                    </span>
                    {props.heading}
                </span>
            }
        />
    );
}
