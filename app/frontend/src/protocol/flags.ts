export const FrameFlags = {
    None: 0,
    // Framework control frame (backend transport.FlagControl): its type is a
    // ControlType, not an application message type.
    Control: 8,
} as const;

export type FrameFlags = (typeof FrameFlags)[keyof typeof FrameFlags];
