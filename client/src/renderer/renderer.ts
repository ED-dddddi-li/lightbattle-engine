import { PlayerState, BulletState, WallState } from '../network/protocol';

// Tank color palette.
const TANK_COLORS = ['#4A90D9', '#E74C3C', '#2ECC71', '#F39C12'];
const TANK_BODY_DARK = ['#3B7AC2', '#C0392B', '#27AE60', '#D68910'];

/**
 * Canvas-based game renderer.
 * Draws tanks, bullets, walls, HUD, and effects.
 */
export class GameRenderer {
  private ctx: CanvasRenderingContext2D;
  private width: number;
  private height: number;
  private particles: Particle[] = [];

  constructor(private canvas: HTMLCanvasElement) {
    this.ctx = canvas.getContext('2d')!;
    this.width = canvas.width;
    this.height = canvas.height;
  }

  /**
   * Clear the canvas and draw the background grid.
   */
  clear(): void {
    const ctx = this.ctx;
    // Dark background.
    ctx.fillStyle = '#1a1a2e';
    ctx.fillRect(0, 0, this.width, this.height);

    // Grid lines.
    ctx.strokeStyle = '#16213e';
    ctx.lineWidth = 1;
    const gridSize = 50;

    for (let x = 0; x <= this.width; x += gridSize) {
      ctx.beginPath();
      ctx.moveTo(x, 0);
      ctx.lineTo(x, this.height);
      ctx.stroke();
    }
    for (let y = 0; y <= this.height; y += gridSize) {
      ctx.beginPath();
      ctx.moveTo(0, y);
      ctx.lineTo(this.width, y);
      ctx.stroke();
    }

    // Map border.
    ctx.strokeStyle = '#e94560';
    ctx.lineWidth = 3;
    ctx.strokeRect(1, 1, this.width - 2, this.height - 2);
  }

  /**
   * Draw a wall / obstacle.
   */
  drawWall(wall: WallState): void {
    const ctx = this.ctx;
    const x = wall.x - wall.width / 2;
    const y = wall.y - wall.height / 2;

    // Shadow.
    ctx.fillStyle = 'rgba(0,0,0,0.3)';
    ctx.fillRect(x + 4, y + 4, wall.width, wall.height);

    // Wall body with gradient.
    const grad = ctx.createLinearGradient(x, y, x + wall.width, y + wall.height);
    grad.addColorStop(0, '#534b62');
    grad.addColorStop(1, '#3d3550');
    ctx.fillStyle = grad;
    ctx.fillRect(x, y, wall.width, wall.height);

    // Border.
    ctx.strokeStyle = '#6c63a0';
    ctx.lineWidth = 2;
    ctx.strokeRect(x, y, wall.width, wall.height);

    // Brick pattern.
    ctx.strokeStyle = 'rgba(108, 99, 160, 0.3)';
    ctx.lineWidth = 1;
    const brickH = 15;
    for (let by = y + brickH; by < y + wall.height; by += brickH) {
      ctx.beginPath();
      ctx.moveTo(x, by);
      ctx.lineTo(x + wall.width, by);
      ctx.stroke();
    }
  }

  /**
   * Draw a tank with turret, tracks, and health bar.
   */
  drawTank(player: PlayerState, colorIndex: number, isLocal: boolean): void {
    const ctx = this.ctx;
    const { x, y, rotation, hp, max_hp, dead, name } = player;

    if (dead) {
      this.drawDeadTank(x, y);
      return;
    }

    const color = TANK_COLORS[colorIndex % TANK_COLORS.length];
    const darkColor = TANK_BODY_DARK[colorIndex % TANK_BODY_DARK.length];
    const size = 40;

    ctx.save();
    ctx.translate(x, y);

    // Shadow.
    ctx.fillStyle = 'rgba(0,0,0,0.3)';
    ctx.beginPath();
    ctx.ellipse(3, 3, size / 2 + 2, size / 2 - 2, 0, 0, Math.PI * 2);
    ctx.fill();

    // Tank body (doesn't rotate with aim).
    ctx.fillStyle = darkColor;
    ctx.fillRect(-size / 2, -size / 2, size, size);
    ctx.fillStyle = color;
    ctx.fillRect(-size / 2 + 3, -size / 2 + 3, size - 6, size - 6);

    // Track marks.
    ctx.fillStyle = darkColor;
    ctx.fillRect(-size / 2 - 3, -size / 2 + 2, 5, size - 4);
    ctx.fillRect(size / 2 - 2, -size / 2 + 2, 5, size - 4);

    // Turret (rotates with aim).
    ctx.rotate(rotation);

    // Barrel.
    ctx.fillStyle = '#333';
    ctx.fillRect(0, -4, size / 2 + 12, 8);
    ctx.fillStyle = '#555';
    ctx.fillRect(2, -3, size / 2 + 8, 6);

    // Turret dome.
    ctx.beginPath();
    ctx.arc(0, 0, 12, 0, Math.PI * 2);
    ctx.fillStyle = color;
    ctx.fill();
    ctx.strokeStyle = darkColor;
    ctx.lineWidth = 2;
    ctx.stroke();

    ctx.restore();

    // Health bar (above tank).
    const barW = 44, barH = 6;
    const barX = x - barW / 2;
    const barY = y - size / 2 - 14;
    const hpRatio = hp / max_hp;

    ctx.fillStyle = 'rgba(0,0,0,0.5)';
    ctx.fillRect(barX - 1, barY - 1, barW + 2, barH + 2);

    // HP color (green -> yellow -> red).
    let hpColor = '#2ecc71';
    if (hpRatio < 0.3) hpColor = '#e74c3c';
    else if (hpRatio < 0.6) hpColor = '#f39c12';

    ctx.fillStyle = '#333';
    ctx.fillRect(barX, barY, barW, barH);
    ctx.fillStyle = hpColor;
    ctx.fillRect(barX, barY, barW * hpRatio, barH);

    // Player name.
    ctx.fillStyle = isLocal ? '#FFD700' : '#ffffff';
    ctx.font = 'bold 12px "Segoe UI", Arial, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText(name, x, barY - 4);

    // Local player indicator.
    if (isLocal) {
      ctx.strokeStyle = '#FFD700';
      ctx.lineWidth = 2;
      ctx.setLineDash([4, 4]);
      ctx.beginPath();
      ctx.arc(x, y, size / 2 + 8, 0, Math.PI * 2);
      ctx.stroke();
      ctx.setLineDash([]);
    }
  }

  /**
   * Draw destroyed tank (wreckage).
   */
  private drawDeadTank(x: number, y: number): void {
    const ctx = this.ctx;
    ctx.save();
    ctx.translate(x, y);
    ctx.globalAlpha = 0.4;

    ctx.fillStyle = '#555';
    ctx.fillRect(-18, -18, 36, 36);

    // Smoke.
    ctx.fillStyle = 'rgba(100, 100, 100, 0.3)';
    ctx.beginPath();
    ctx.arc(0, -10, 15, 0, Math.PI * 2);
    ctx.fill();

    ctx.globalAlpha = 1;
    ctx.restore();

    // Respawn text.
    ctx.fillStyle = '#e94560';
    ctx.font = 'bold 10px Arial';
    ctx.textAlign = 'center';
    ctx.fillText('RESPAWNING...', x, y + 30);
  }

  /**
   * Draw a bullet.
   */
  drawBullet(bullet: BulletState): void {
    const ctx = this.ctx;

    // Glow effect.
    ctx.save();
    ctx.shadowColor = '#FFD700';
    ctx.shadowBlur = 10;

    ctx.fillStyle = '#FFD700';
    ctx.beginPath();
    ctx.arc(bullet.x, bullet.y, 4, 0, Math.PI * 2);
    ctx.fill();

    ctx.restore();

    // Trail.
    const trailLen = 12;
    const tx = bullet.x - Math.cos(bullet.rotation) * trailLen;
    const ty = bullet.y - Math.sin(bullet.rotation) * trailLen;

    const grad = ctx.createLinearGradient(tx, ty, bullet.x, bullet.y);
    grad.addColorStop(0, 'rgba(255, 215, 0, 0)');
    grad.addColorStop(1, 'rgba(255, 215, 0, 0.8)');

    ctx.strokeStyle = grad;
    ctx.lineWidth = 3;
    ctx.beginPath();
    ctx.moveTo(tx, ty);
    ctx.lineTo(bullet.x, bullet.y);
    ctx.stroke();
  }

  /**
   * Draw the HUD: scoreboard and kill feed.
   */
  drawHUD(players: PlayerState[], localClientId: string, killFeed: KillFeedEntry[]): void {
    const ctx = this.ctx;

    // Sort by kills descending.
    const sorted = [...players].sort((a, b) => b.kills - a.kills);

    // Scoreboard background.
    const sbX = this.width - 200, sbY = 10;
    const sbH = 30 + sorted.length * 22;

    ctx.fillStyle = 'rgba(0, 0, 0, 0.6)';
    ctx.fillRect(sbX, sbY, 190, sbH);
    ctx.strokeStyle = '#e94560';
    ctx.lineWidth = 1;
    ctx.strokeRect(sbX, sbY, 190, sbH);

    ctx.fillStyle = '#e94560';
    ctx.font = 'bold 13px "Segoe UI", Arial, sans-serif';
    ctx.textAlign = 'left';
    ctx.fillText('SCOREBOARD', sbX + 10, sbY + 20);

    sorted.forEach((p, i) => {
      const isMe = p.client_id === localClientId;
      ctx.fillStyle = isMe ? '#FFD700' : '#ccc';
      ctx.font = `${isMe ? 'bold ' : ''}11px "Segoe UI", Arial, sans-serif`;
      const y = sbY + 40 + i * 22;
      ctx.fillText(`${p.name}`, sbX + 10, y);
      ctx.fillText(`K:${p.kills} D:${p.deaths}`, sbX + 110, y);
    });

    // Kill feed (bottom-left).
    const now = Date.now();
    const recentKills = killFeed.filter(k => now - k.time < 5000);
    recentKills.slice(-5).forEach((k, i) => {
      const alpha = Math.max(0, 1 - (now - k.time) / 5000);
      ctx.globalAlpha = alpha;
      ctx.fillStyle = '#e94560';
      ctx.font = '12px "Segoe UI", Arial, sans-serif';
      ctx.textAlign = 'left';
      ctx.fillText(`${k.killer} eliminated ${k.victim}`, 10, this.height - 20 - i * 18);
    });
    ctx.globalAlpha = 1;

    // Controls hint.
    ctx.fillStyle = 'rgba(255,255,255,0.3)';
    ctx.font = '11px "Segoe UI", Arial, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('WASD: Move | Mouse: Aim | Click: Shoot', this.width / 2, this.height - 10);
  }

  /**
   * Draw minimap.
   */
  drawMinimap(players: PlayerState[], localClientId: string, mapW: number, mapH: number): void {
    const ctx = this.ctx;
    const mmW = 150, mmH = 100;
    const mmX = 10, mmY = 10;
    const scaleX = mmW / mapW, scaleY = mmH / mapH;

    ctx.fillStyle = 'rgba(0,0,0,0.5)';
    ctx.fillRect(mmX, mmY, mmW, mmH);
    ctx.strokeStyle = '#555';
    ctx.lineWidth = 1;
    ctx.strokeRect(mmX, mmY, mmW, mmH);

    players.forEach(p => {
      if (p.dead) return;
      const isMe = p.client_id === localClientId;
      ctx.fillStyle = isMe ? '#FFD700' : '#e94560';
      ctx.beginPath();
      ctx.arc(mmX + p.x * scaleX, mmY + p.y * scaleY, isMe ? 4 : 3, 0, Math.PI * 2);
      ctx.fill();
    });
  }

  /**
   * Update and draw particles.
   */
  updateParticles(dt: number): void {
    const ctx = this.ctx;
    this.particles = this.particles.filter(p => p.life > 0);

    this.particles.forEach(p => {
      p.x += p.vx * dt;
      p.y += p.vy * dt;
      p.life -= dt;

      const alpha = Math.max(0, p.life / p.maxLife);
      ctx.globalAlpha = alpha;
      ctx.fillStyle = p.color;
      ctx.beginPath();
      ctx.arc(p.x, p.y, p.size * alpha, 0, Math.PI * 2);
      ctx.fill();
    });
    ctx.globalAlpha = 1;
  }

  /**
   * Spawn explosion particles at a position.
   */
  spawnExplosion(x: number, y: number): void {
    const colors = ['#e94560', '#FFD700', '#FF6B35', '#fff'];
    for (let i = 0; i < 15; i++) {
      const angle = Math.random() * Math.PI * 2;
      const speed = 50 + Math.random() * 150;
      this.particles.push({
        x, y,
        vx: Math.cos(angle) * speed,
        vy: Math.sin(angle) * speed,
        life: 0.3 + Math.random() * 0.5,
        maxLife: 0.8,
        size: 2 + Math.random() * 4,
        color: colors[Math.floor(Math.random() * colors.length)],
      });
    }
  }
}

interface Particle {
  x: number; y: number;
  vx: number; vy: number;
  life: number; maxLife: number;
  size: number; color: string;
}

export interface KillFeedEntry {
  killer: string;
  victim: string;
  time: number;
}
