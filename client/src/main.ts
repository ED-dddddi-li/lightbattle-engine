import { Game } from './game';

/**
 * Entry point — shows a join screen, then starts the game.
 */

const joinScreen = document.getElementById('join-screen') as HTMLDivElement;
const gameScreen = document.getElementById('game-screen') as HTMLDivElement;
const nameInput = document.getElementById('player-name') as HTMLInputElement;
const joinBtn = document.getElementById('join-btn') as HTMLButtonElement;
const canvas = document.getElementById('game-canvas') as HTMLCanvasElement;

let game: Game | null = null;

joinBtn.addEventListener('click', () => startGame());
nameInput.addEventListener('keypress', (e) => {
  if (e.key === 'Enter') startGame();
});

async function startGame() {
  const name = nameInput.value.trim() || 'Player';
  joinScreen.style.display = 'none';
  gameScreen.style.display = 'block';

  // Determine WebSocket URL.
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const wsUrl = `${protocol}//${window.location.host}/ws`;

  canvas.width = 1200;
  canvas.height = 800;

  game = new Game(canvas, wsUrl);
  await game.start(name);
}
