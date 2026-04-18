import { PlayerState, BulletState } from '../network/protocol';

interface EntitySnapshot {
  x: number;
  y: number;
  rotation: number;
  timestamp: number;
}

/**
 * Interpolator smooths entity positions between server snapshots.
 * Uses a 100ms render delay for smooth interpolation.
 */
export class Interpolator {
  private buffer: Map<number, EntitySnapshot[]> = new Map();
  private renderDelay: number = 100; // ms behind server time

  /**
   * Push a new snapshot for an entity.
   */
  pushState(entityId: number, x: number, y: number, rotation: number): void {
    if (!this.buffer.has(entityId)) {
      this.buffer.set(entityId, []);
    }

    const snapshots = this.buffer.get(entityId)!;
    snapshots.push({ x, y, rotation, timestamp: Date.now() });

    // Keep only last 10 snapshots.
    if (snapshots.length > 10) {
      snapshots.shift();
    }
  }

  /**
   * Get interpolated position for an entity.
   */
  getInterpolated(entityId: number): { x: number; y: number; rotation: number } | null {
    const snapshots = this.buffer.get(entityId);
    if (!snapshots || snapshots.length < 2) {
      // Not enough data — return latest if available.
      if (snapshots && snapshots.length === 1) {
        return { x: snapshots[0].x, y: snapshots[0].y, rotation: snapshots[0].rotation };
      }
      return null;
    }

    const renderTime = Date.now() - this.renderDelay;

    // Find the two snapshots to interpolate between.
    let prev = snapshots[0];
    let next = snapshots[1];

    for (let i = 0; i < snapshots.length - 1; i++) {
      if (snapshots[i].timestamp <= renderTime && snapshots[i + 1].timestamp >= renderTime) {
        prev = snapshots[i];
        next = snapshots[i + 1];
        break;
      }
    }

    // If render time is past all snapshots, use latest.
    if (renderTime >= snapshots[snapshots.length - 1].timestamp) {
      const latest = snapshots[snapshots.length - 1];
      return { x: latest.x, y: latest.y, rotation: latest.rotation };
    }

    // Linear interpolation.
    const range = next.timestamp - prev.timestamp;
    if (range <= 0) {
      return { x: next.x, y: next.y, rotation: next.rotation };
    }

    const t = Math.max(0, Math.min(1, (renderTime - prev.timestamp) / range));

    return {
      x: prev.x + (next.x - prev.x) * t,
      y: prev.y + (next.y - prev.y) * t,
      rotation: this.lerpAngle(prev.rotation, next.rotation, t),
    };
  }

  /**
   * Remove entity from interpolation buffer.
   */
  removeEntity(entityId: number): void {
    this.buffer.delete(entityId);
  }

  /**
   * Linearly interpolate between two angles (handling wraparound).
   */
  private lerpAngle(a: number, b: number, t: number): number {
    let diff = b - a;
    while (diff > Math.PI) diff -= 2 * Math.PI;
    while (diff < -Math.PI) diff += 2 * Math.PI;
    return a + diff * t;
  }
}
