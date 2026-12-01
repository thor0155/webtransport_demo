export interface ReconnectOptions {
    enabled: boolean;

    maxAttempts: number;
    // unit ms
    initialDelay: number;
    // unit ms
    maxDelay: number;

    multiplier: number;

    onReconnect: () => Promise<void>;
    onReconnectStart: () => void;
    // called when a reconnect is requested but every attempt has been used
    onGiveUp?: () => void;
}
