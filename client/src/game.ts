import { GameSocket } from './network/socket';
import { MessageType, WelcomePayload, SnapshotPayload, PlayerState, BulletState, WallState } from './network/protocol';
import { InputManager } from './input/input';
import { Interpolator } from './interpolation/interpolator';
import { GameRenderer, KillFeedEntry } from './renderer/renderer';

/**
 * Main game class — ties together networking, input, simulation, and rendering.
 */
export class Game {
  private socket: GameSocket;
  private input: InputManager;
  private renderer: GameRenderer;
  private interpolator: Interpolator;

  // Game state.
  private clientId: string = '';
  private entityId: number = 0;
  private mapW: number = 1200;
  private mapH: number = 800;

  private players: PlayerState[] = [];
  private bullets: BulletState[] = [];
  private walls: WallState[] = [];
  private killFeed: KillFeedEntry[] = [];

  // Track known bullets for explosion effects.
  private knownBullets: Set<number> = new Set();

  private lastTime: number = 0;
  private running: boolean = false;

  constructor(canvas: HTMLCanvasElement, wsUrl: string) {
    this.socket = new GameSocket(wsUrl);
    this.input = new InputManager(canvas);
    this.renderer = new GameRenderer(canvas);
    this.interpolator = new Interpolator();

    this.setupNetworkHandlers();
  }

  private setupNetworkHandlers(): void {
    this.socket.on(MessageType.Welcome, (msg) => {
      const payload = msg.payload as WelcomePayload;
      this.clientId = payload.client_id;
      this.entityId = payload.entity_id;
      this.mapW = payload.map_w;
      this.mapH = payload.map_h;
      console.log(`[Game] Welcome! ID=${this.clientId}, Entity=${this.entityId}`);
    });

    this.socket.on(MessageType.Snapshot, (msg) => {
      const snapshot = msg.payload as SnapshotPayload;
      this.players = snapshot.players || [];
      this.walls = snapshot.walls || [];

      // Detect bullet disappearances (hits) for explosion effects.
      const newBulletIds = new Set((snapshot.bullets || []).map(b => b.entity_id));
      this.knownBullets.forEach(id => {
        if (!newBulletIds.has(id)) {
          // Bullet disappeared — find its last position.
          const old = this.bullets.find(b => b.entity_id === id);
          if (old) {
            this.renderer.spawnExplosion(old.x, old.y);
          }
        }
      });
      this.knownBullets = newBulletIds;
      this.bullets = snapshot.bullets || [];

      // Push positions to interpolator.
      this.players.forEach(p => {
        this.interpolator.pushState(p.entity_id, p.x, p.y, p.rotation);
      });
    });

    this.socket.on(MessageType.KillFeed, (msg) => {
      const payload = msg.payload as { killer_name: string; victim_name: string };
      this.killFeed.push({
        killer: payload.killer_name,
        victim: payload.victim_name,
        time: Date.now(),
      });
    });

    this.socket.on(MessageType.PlayerJoin, (msg) => {
      console.log(`[Game] Player joined: ${msg.payload.name}`);
    });

    this.socket.on(MessageType.PlayerLeave, (msg) => {
      console.log(`[Game] Player left: ${msg.payload.name}`);
    });
  }

  async start(playerName: string): Promise<void> {
    await this.socket.connect();
    this.socket.join(playerName);
    this.running = true;
    this.lastTime = performance.now();
    requestAnimationFrame((t) => this.loop(t));
  }

  private loop(timestamp: number): void {
    if (!this.running) return;

    const dt = (timestamp - this.lastTime) / 1000;
    this.lastTime = timestamp;

    this.update(dt);
    this.render(dt);

    requestAnimationFrame((t) => this.loop(t));
  }

  private update(dt: number): void {
    // Get local player for aim calculation.
    const localPlayer = this.players.find(p => p.client_id === this.clientId);
    if (!localPlayer) return;

    const movement = this.input.getMovement();
    const aimAngle = this.input.getAimAngle(localPlayer.x, localPlayer.y);
    const shooting = this.input.isShooting();

    this.socket.sendInput({
      move_x: movement.x,
      move_y: movement.y,
      aim_angle: aimAngle,
      shooting: shooting,
    });
  }

  private render(dt: number): void {
    this.renderer.clear();

    // Draw walls.
    this.walls.forEach(w => this.renderer.drawWall(w));

    // Draw bullets.
    this.bullets.forEach(b => this.renderer.drawBullet(b));

    // Draw tanks with interpolation.
    this.players.forEach((player, index) => {
      const interp = this.interpolator.getInterpolated(player.entity_id);
      const renderPlayer = interp
        ? { ...player, x: interp.x, y: interp.y, rotation: interp.rotation }
        : player;

      const isLocal = player.client_id === this.clientId;
      this.renderer.drawTank(renderPlayer, index, isLocal);
    });

    // Draw particles.
    this.renderer.updateParticles(dt);

    // Draw HUD.
    this.renderer.drawHUD(this.players, this.clientId, this.killFeed);
    this.renderer.drawMinimap(this.players, this.clientId, this.mapW, this.mapH);
  }

  stop(): void {
    this.running = false;
    this.socket.disconnect();
  }
}
