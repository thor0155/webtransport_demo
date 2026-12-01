import type { FrameFlags } from "./flags";
import type { MessageType } from "./opcode";

export interface Frame {
    type: MessageType;
    payload: Uint8Array;
    // Set on received frames; FrameFlags.Control marks a control frame.
    flags?: FrameFlags;
}
