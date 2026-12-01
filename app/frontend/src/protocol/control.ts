import { FrameFlags } from "./flags";
import type { Frame } from "./frame";

// Control frame types (backend transport.ControlType).
export const ControlType = {
    // Last frame the server writes before closing the connection. It carries
    // the close code and reason in-band, because Chrome often reports a
    // WebTransport session closed by the server as "Connection lost",
    // without the close code.
    Close: 1,
} as const;

export interface CloseNotice {
    code: number;
    reason: string;
}

export function isControlFrame(frame: Frame): boolean {
    return frame.flags === FrameFlags.Control;
}

// decodeCloseNotice parses a ControlClose frame:
// | code uint32 (big endian) | reason (UTF-8) |
export function decodeCloseNotice(frame: Frame): CloseNotice | null {
    if (!isControlFrame(frame) || frame.type !== ControlType.Close || frame.payload.length < 4) {
        return null;
    }
    const view = new DataView(
        frame.payload.buffer,
        frame.payload.byteOffset,
        frame.payload.byteLength,
    );

    return {
        code: view.getUint32(0, false),
        reason: new TextDecoder().decode(frame.payload.subarray(4)),
    };
}
