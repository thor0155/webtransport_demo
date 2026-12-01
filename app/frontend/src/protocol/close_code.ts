// Application close codes sent by the server when it closes the session
// (backend realtime transport.CloseCode, carried as the WebTransport
// session error code).
export const CloseCode = {
    // The server ended the session on purpose (e.g. kicked). Do not reconnect.
    Normal: 0,
    // The server is shutting down or temporarily unavailable. Reconnect.
    Maintenance: 1,
    // The session was rejected (handshake failed, e.g. the user is already
    // online) or terminated by a handler. Reconnecting would fail again.
    Illegal: 2,
} as const;

export type CloseCode = (typeof CloseCode)[keyof typeof CloseCode];

// shouldReconnect reports whether a session closed by the server with code
// may be retried. An unknown or missing code (connection lost) is retried.
export function shouldReconnect(code: number | undefined): boolean {
    return code !== CloseCode.Normal && code !== CloseCode.Illegal;
}
