export interface TransportCloseEvent {
    reason: "local" | "remote" | "error";

    // Close code sent by the server, for a "remote" close (see CloseCode).
    code?: number;

    // Close reason text sent by the server, for a "remote" close.
    message?: string;

    error?: Error;
}
