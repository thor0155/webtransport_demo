import type { ChatState } from "@/models/chat-state";
import type { ChatHistoryResponse, ChatMessage } from "@/protocol/payload/chat";
import { ConnectionState } from "@/models/connect-state";
import type { WelcomePayload } from "@/protocol/payload/connection";
import type {
    JoinPayload,
    LeavePayload,
    MembersPayload,
    RoomInfoPayload,
} from "@/protocol/payload/room";
import type { ChatEventType } from "@/models/chat-event";
import type { LogLevel } from "@/models/log";

const MAX_EVENTS = 200;

export function applyLog(state: ChatState, level: LogLevel, message: string): ChatState {
    return {
        ...state,
        currentLog: { level, message },
    };
}

export function applyEventAndLog(state: ChatState, level: LogLevel, message: string): ChatState {
    return applyEvent(applyLog(state, level, message), level, message);
}

export function applyConnecting(
    state: ChatState,
    userId: string,
    userName: string,
    room: string,
): ChatState {
    return {
        ...state,

        connectionState: ConnectionState.Connecting,
        userId: userId,
        userName: userName,
        room,
        members: [],
        messages: [],
        events: [],
        chatHistory: {
            cursor: null,
            hasMore: true,
            loading: false,
        },
    };
}

export function applyReconnect(state: ChatState): ChatState {
    return {
        ...state,
        connectionState: ConnectionState.Reconnecting,
    };
}

export function applyEventAndReconnect(state: ChatState): ChatState {
    return applyEvent(applyReconnect(state), "reconnect", "reconnecting");
}

export function applyConnected(state: ChatState): ChatState {
    return {
        ...state,
        connectionState: ConnectionState.Connected,
    };
}

export function applyEventAndConnected(state: ChatState): ChatState {
    return applyEvent(applyConnected(state), "connect", "connected");
}
export function applyDisconnected(state: ChatState): ChatState {
    return {
        ...state,
        connectionState: ConnectionState.Disconnected,
    };
}

export function applyEventAndDisconnected(state: ChatState): ChatState {
    return applyEvent(applyDisconnected(state), "disconnect", "disconnected");
}

export function applyWelcome(state: ChatState, payload: WelcomePayload): ChatState {
    return {
        ...state,
        userId: payload.userId,
        session: payload.session,
    };
}

export function applyMembers(state: ChatState, payload: MembersPayload): ChatState {
    return {
        ...state,

        members: payload.members,
    };
}

export function applyJoin(state: ChatState, payload: JoinPayload): ChatState {
    const members = [...state.members];

    const index = members.findIndex((m) => m.id === payload.id);

    if (index >= 0) {
        members[index] = payload;
    } else {
        members.push(payload);
    }

    return {
        ...state,
        members,
    };
}

export function applyEventAndJoin(state: ChatState, payload: JoinPayload): ChatState {
    return applyEvent(applyJoin(state, payload), "join", `${payload.id} joined`);
}

export function applyLeave(state: ChatState, payload: LeavePayload): ChatState {
    return {
        ...state,

        members: state.members.map((member) =>
            // match the session too: when a login replaced an older session
            // of the same user, the old session's leave arrives after the
            // new join and must not mark the user offline
            member.id === payload.userId && member.session === payload.session
                ? {
                      ...member,
                      online: false,
                  }
                : member,
        ),
    };
}

export function applyEventAndLeave(state: ChatState, payload: LeavePayload): ChatState {
    return applyEvent(applyLeave(state, payload), "leave", `${payload.userId} left`);
}

export function applyChat(state: ChatState, payload: ChatMessage): ChatState {
    if (state.messages.some((m) => m.id === payload.id)) {
        return state; // already loaded with the history
    }
    return {
        ...state,
        messages: [
            ...state.messages,
            {
                id: payload.id,
                senderId: payload.senderId,
                senderName: payload.senderName,
                text: payload.text,
                timestamp: payload.timestamp,
            },
        ],
    };
}

export function applyEvent(state: ChatState, type: ChatEventType, message: string): ChatState {
    return {
        ...state,

        events: [
            ...state.events,
            {
                id: crypto.randomUUID(),
                type,
                message,
                timestamp: Date.now(),
            },
        ].slice(-MAX_EVENTS),
    };
}

export function applyClearEvents(state: ChatState): ChatState {
    return {
        ...state,
        events: [],
    };
}

export function applyRoomInfo(state: ChatState, payload: RoomInfoPayload): ChatState {
    return {
        ...state,
        roomInfo: payload,
    };
}

export function applyChatHistoryStart(state: ChatState): ChatState {
    return {
        ...state,
        chatHistory: {
            ...state.chatHistory,
            loading: true,
        },
    };
}

// applyChatHistoryLoaded applies one page of history (newest first in the
// payload). latest marks the page fetched with no cursor, i.e. right after a
// welcome: the first login, or a reconnect while messages are already shown.
export function applyChatHistoryLoaded(
    state: ChatState,
    payload: ChatHistoryResponse,
    latest: boolean,
): ChatState {
    const page = [...(payload.messages ?? [])].reverse(); // oldest first
    const nextHistory = {
        cursor: payload.nextCursor,
        hasMore: payload.nextCursor !== null,
        loading: false,
    };

    if (!latest) {
        // an older page goes on top; skip anything already shown
        const known = new Set(state.messages.map((m) => m.id));
        return {
            ...state,
            messages: [...page.filter((m) => !known.has(m.id)), ...state.messages],
            chatHistory: nextHistory,
        };
    }

    const known = new Set(state.messages.map((m) => m.id));
    const overlaps = page.some((m) => known.has(m.id));
    if (state.messages.length > 0 && overlaps) {
        // Reconnect: the latest page joins what is shown without a gap. Add
        // only what was missed and keep the cursor, so older pages already
        // loaded are not fetched again.
        return {
            ...state,
            messages: mergeByTime(
                state.messages,
                page.filter((m) => !known.has(m.id)),
            ),
            chatHistory: { ...state.chatHistory, loading: false },
        };
    }

    // First load, or a reconnect that missed more than a page (a gap would
    // remain): start over from the latest page. Live messages received
    // meanwhile that are newer than the page are kept.
    const pageIds = new Set(page.map((m) => m.id));
    const newest = page.at(-1)?.timestamp ?? -Infinity;
    const live = state.messages.filter((m) => !pageIds.has(m.id) && m.timestamp >= newest);
    return {
        ...state,
        messages: mergeByTime(page, live),
        chatHistory: nextHistory,
    };
}

// mergeByTime merges two message lists, each in time order, keeping time order.
function mergeByTime(a: ChatMessage[], b: ChatMessage[]): ChatMessage[] {
    if (b.length === 0) return a;
    return [...a, ...b].sort((x, y) => x.timestamp - y.timestamp); // stable: ties keep order
}

export function applyChatHistoryError(state: ChatState): ChatState {
    return {
        ...state,
        chatHistory: {
            ...state.chatHistory,
            loading: false,
        },
    };
}
