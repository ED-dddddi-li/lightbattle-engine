import { Message, MessageType, InputPayload } from './protocol';

export type MessageHandler = (msg: Message) => void;

/**
 * WebSocket connection manager with auto-reconnect.
 */
export class GameSocket {
  private ws: WebSocket | null = null;
  private url: string;
  private handlers: Map<MessageType, MessageHandler[]> = new Map();
  private inputSeq: number = 0;
  private reconnectAttempts: number = 0;
  private maxReconnect: number = 5;

  constructor(url: string) {
    this.url = url;
  }

  connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      this.ws = new WebSocket(this.url);

      this.ws.onopen = () => {
        console.log('[Socket] Connected');
        this.reconnectAttempts = 0;
        resolve();
      };

      this.ws.onmessage = (event) => {
        try {
          const msg: Message = JSON.parse(event.data);
          this.dispatch(msg);
        } catch (e) {
          console.error('[Socket] Parse error:', e);
        }
      };

      this.ws.onclose = () => {
        console.log('[Socket] Disconnected');
        this.tryReconnect();
      };

      this.ws.onerror = (err) => {
        console.error('[Socket] Error:', err);
        reject(err);
      };
    });
  }

  on(type: MessageType, handler: MessageHandler): void {
    if (!this.handlers.has(type)) {
      this.handlers.set(type, []);
    }
    this.handlers.get(type)!.push(handler);
  }

  private dispatch(msg: Message): void {
    const handlers = this.handlers.get(msg.type);
    if (handlers) {
      handlers.forEach(h => h(msg));
    }
  }

  send(type: MessageType, payload: any): void {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type, payload }));
    }
  }

  sendInput(input: Omit<InputPayload, 'seq'>): void {
    this.inputSeq++;
    this.send(MessageType.Input, { ...input, seq: this.inputSeq });
  }

  join(name: string): void {
    this.send(MessageType.Join, { name });
  }

  private tryReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnect) {
      console.log('[Socket] Max reconnect attempts reached');
      return;
    }
    this.reconnectAttempts++;
    const delay = Math.min(1000 * this.reconnectAttempts, 5000);
    console.log(`[Socket] Reconnecting in ${delay}ms...`);
    setTimeout(() => this.connect(), delay);
  }

  disconnect(): void {
    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }
  }
}
