// Message types matching server protocol.
export enum MessageType {
  // Client -> Server
  Join = 'join',
  Input = 'input',
  Leave = 'leave',
  // Server -> Client
  Welcome = 'welcome',
  Snapshot = 'snapshot',
  PlayerJoin = 'player_join',
  PlayerLeave = 'player_leave',
  KillFeed = 'kill_feed',
}

export interface Message {
  type: MessageType;
  payload: any;
}

export interface WelcomePayload {
  client_id: string;
  entity_id: number;
  map_w: number;
  map_h: number;
}

export interface PlayerState {
  entity_id: number;
  client_id: string;
  name: string;
  x: number;
  y: number;
  rotation: number;
  hp: number;
  max_hp: number;
  dead: boolean;
  score: number;
  kills: number;
  deaths: number;
}

export interface BulletState {
  entity_id: number;
  x: number;
  y: number;
  rotation: number;
}

export interface WallState {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface SnapshotPayload {
  tick: number;
  players: PlayerState[];
  bullets: BulletState[];
  walls: WallState[];
}

export interface InputPayload {
  move_x: number;
  move_y: number;
  aim_angle: number;
  shooting: boolean;
  seq: number;
}
