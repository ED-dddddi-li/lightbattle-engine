/**
 * InputManager captures keyboard and mouse state each frame.
 */
export class InputManager {
  private keys: Set<string> = new Set();
  private mouseX: number = 0;
  private mouseY: number = 0;
  private mouseDown: boolean = false;
  private canvas: HTMLCanvasElement;

  constructor(canvas: HTMLCanvasElement) {
    this.canvas = canvas;
    this.bindEvents();
  }

  private bindEvents(): void {
    window.addEventListener('keydown', (e) => {
      this.keys.add(e.key.toLowerCase());
    });

    window.addEventListener('keyup', (e) => {
      this.keys.delete(e.key.toLowerCase());
    });

    this.canvas.addEventListener('mousemove', (e) => {
      const rect = this.canvas.getBoundingClientRect();
      this.mouseX = e.clientX - rect.left;
      this.mouseY = e.clientY - rect.top;
    });

    this.canvas.addEventListener('mousedown', (e) => {
      if (e.button === 0) this.mouseDown = true;
    });

    this.canvas.addEventListener('mouseup', (e) => {
      if (e.button === 0) this.mouseDown = false;
    });

    // Prevent right-click context menu on canvas.
    this.canvas.addEventListener('contextmenu', (e) => e.preventDefault());
  }

  /** Returns movement vector from WASD keys. */
  getMovement(): { x: number; y: number } {
    let x = 0, y = 0;
    if (this.keys.has('w') || this.keys.has('arrowup')) y = -1;
    if (this.keys.has('s') || this.keys.has('arrowdown')) y = 1;
    if (this.keys.has('a') || this.keys.has('arrowleft')) x = -1;
    if (this.keys.has('d') || this.keys.has('arrowright')) x = 1;
    return { x, y };
  }

  /** Returns aim angle in radians from player position to mouse. */
  getAimAngle(playerScreenX: number, playerScreenY: number): number {
    const dx = this.mouseX - playerScreenX;
    const dy = this.mouseY - playerScreenY;
    return Math.atan2(dy, dx);
  }

  /** Returns true if left mouse button is held. */
  isShooting(): boolean {
    return this.mouseDown;
  }

  getMousePos(): { x: number; y: number } {
    return { x: this.mouseX, y: this.mouseY };
  }
}
