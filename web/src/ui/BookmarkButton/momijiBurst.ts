const LIGHT_PIGMENTS = ["#C42824", "#D65328", "#9E1D1A", "#8A2438", "#8C3B20"] as const;
const DARK_PIGMENTS = ["#F06E65", "#F2845C", "#D94B43", "#E06C80", "#C97A57"] as const;
const MAX_PARTICLES = 96;

const LEAF_BLADE_D =
  "M16 22.32 C15.45 23.52 14.41 24.94 11.55 25.4 C11.91 22.49 12.55 21.87 12.09 22.71 C11.12 23.23 8.2 23.63 3.61 21.23 C8.05 18.48 10.52 18.44 10.33 18.85 C9.36 18.58 6.85 16.26 4.81 10.37 C10.75 12.02 12.95 14.34 13.11 14.59 C12.94 13.4 12.88 9.18 16 2.5 C19.12 9.18 19.06 13.4 18.89 14.59 C19.05 14.34 21.25 12.02 27.19 10.37 C25.15 16.26 22.64 18.58 21.67 18.85 C21.48 18.44 23.95 18.48 28.39 21.23 C23.8 23.63 20.88 23.23 19.91 22.71 C19.45 21.87 20.09 22.49 20.45 25.4 C17.59 24.94 16.55 23.52 16 22.32 Z";

interface LeafParticle {
  x: number;
  y: number;
  vx: number;
  vy: number;
  rot: number;
  vRot: number;
  tilt: number;
  vTilt: number;
  swayPhase: number;
  swayAmp: number;
  scale: number;
  color: string;
  bornAt: number;
  lifeMs: number;
}

let sharedCanvas: HTMLCanvasElement | null = null;
let sharedParticles: LeafParticle[] = [];
let rafId: number | null = null;
let lastFrameAt = 0;
let cachedLeafPath: Path2D | null = null;

function isDarkTheme(): boolean {
  const meta = document.querySelector('meta[name="color-scheme"]')?.getAttribute("content");
  if (meta === "dark") return true;
  if (meta === "light") return false;
  return (
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-color-scheme: dark)").matches
  );
}

function teardownCanvas() {
  if (rafId !== null) {
    window.cancelAnimationFrame(rafId);
    rafId = null;
  }
  sharedParticles = [];
  if (sharedCanvas) {
    sharedCanvas.remove();
    sharedCanvas = null;
  }
}

function tick(now: number) {
  const canvas = sharedCanvas;
  const ctx = canvas?.getContext("2d") ?? null;
  if (!canvas?.isConnected || !ctx || !cachedLeafPath) {
    teardownCanvas();
    return;
  }

  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  if (canvas.width !== Math.round(vw * dpr) || canvas.height !== Math.round(vh * dpr)) {
    canvas.width = Math.round(vw * dpr);
    canvas.height = Math.round(vh * dpr);
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, vw, vh);

  const dt = Math.min(Math.max((now - lastFrameAt) / 1000, 0), 0.05);
  lastFrameAt = now;
  const nextAlive: LeafParticle[] = [];

  for (const p of sharedParticles) {
    const age = now - p.bornAt;
    if (age < 0) {
      nextAlive.push(p);
      continue;
    }
    if (age >= p.lifeMs) continue;
    const progress = age / p.lifeMs;
    const drag = 0.28 ** dt;
    p.vx *= drag;
    p.vy = p.vy * drag + 145 * dt;
    p.x += (p.vx + Math.sin(p.swayPhase + age * 0.007) * p.swayAmp) * dt;
    p.y += p.vy * dt;
    p.rot += p.vRot * dt;
    p.tilt += p.vTilt * dt;

    const alpha = progress < 0.65 ? 0.92 : 0.92 * (1 - (progress - 0.65) / 0.35);
    ctx.save();
    ctx.translate(p.x, p.y);
    ctx.rotate(p.rot);
    ctx.scale(p.scale * Math.max(0.22, Math.abs(Math.cos(p.tilt))), p.scale);
    ctx.translate(-16, -16);
    ctx.fillStyle = p.color;
    ctx.globalAlpha = Math.max(0, alpha);
    ctx.fill(cachedLeafPath);
    ctx.restore();

    nextAlive.push(p);
  }

  sharedParticles = nextAlive;
  if (sharedParticles.length === 0) {
    teardownCanvas();
    return;
  }
  rafId = window.requestAnimationFrame(tick);
}

export interface MomijiBurstOptions {
  origin?: "bookmark" | "center";
}

/** Triggers a lightweight Canvas 2D burst of Tatsutagawa autumn Momiji leaves from `originEl`. */
export function triggerMomijiBurst(
  originEl: HTMLElement | null,
  options?: MomijiBurstOptions,
): void {
  if (typeof window === "undefined" || typeof document === "undefined" || !originEl) return;
  if (typeof Path2D === "undefined") return;
  if (
    typeof window.matchMedia === "function" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  ) {
    return;
  }

  if (sharedCanvas && !sharedCanvas.isConnected) {
    teardownCanvas();
  }

  cachedLeafPath ??= new Path2D(LEAF_BLADE_D);
  if (!sharedCanvas) {
    sharedCanvas = document.createElement("canvas");
    sharedCanvas.className = "momiji-confetti-canvas";
    sharedCanvas.setAttribute("aria-hidden", "true");
    document.body.appendChild(sharedCanvas);
  }

  const origin = options?.origin ?? "bookmark";
  const rect = originEl.getBoundingClientRect();
  const ox =
    origin === "center" || rect.width <= 44
      ? rect.left + rect.width * 0.5
      : rect.left + Math.min(20, rect.width * 0.35);
  const oy = rect.top + rect.height * 0.5;
  const palette = isDarkTheme() ? DARK_PIGMENTS : LIGHT_PIGMENTS;
  const count = 14 + Math.floor(Math.random() * 5);
  const now = performance.now();

  for (let i = 0; i < count; i++) {
    const angle = -Math.PI * 0.5 + (Math.random() - 0.5) * Math.PI * 1.15;
    const speed = 75 + Math.random() * 115;
    sharedParticles.push({
      x: ox + (Math.random() - 0.5) * 8,
      y: oy + (Math.random() - 0.5) * 6,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed - 20,
      rot: Math.random() * Math.PI * 2,
      vRot: (Math.random() - 0.5) * 4.5,
      tilt: Math.random() * Math.PI,
      vTilt: 3 + Math.random() * 4,
      swayPhase: Math.random() * Math.PI * 2,
      swayAmp: 16 + Math.random() * 22,
      scale: 0.36 + Math.random() * 0.16,
      color: palette[i % palette.length] ?? palette[0],
      bornAt: now + Math.random() * 60,
      lifeMs: 1020 + Math.random() * 200,
    });
  }

  if (sharedParticles.length > MAX_PARTICLES) {
    sharedParticles = sharedParticles.slice(sharedParticles.length - MAX_PARTICLES);
  }

  if (rafId === null) {
    lastFrameAt = now;
    rafId = window.requestAnimationFrame(tick);
  }
}
