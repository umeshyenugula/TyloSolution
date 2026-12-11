import React, { useEffect, useRef } from 'react';
import { useTheme } from '../hooks/useTheme';

/**
 * Kinetic architectural canvas backdrop with smooth 60fps nodes,
 * hairline vectors, and subtle orbital arcs in Electric Cobalt (#0009F2) and Ink tones.
 */
export function AmbientCanvas({ className = '' }: { className?: string }) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const { dark } = useTheme();

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const prefersReduced =
      typeof window !== 'undefined' &&
      window.matchMedia &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    let animId = 0;
    let width = 0;
    let height = 0;
    const pointer = { x: -9999, y: -9999 };

    interface Particle {
      x: number;
      y: number;
      vx: number;
      vy: number;
      r: number;
      accent: boolean;
      phase: number;
    }

    let particles: Particle[] = [];

    const resize = () => {
      const rect = canvas.getBoundingClientRect();
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      width = Math.max(rect.width, 320);
      height = Math.max(rect.height, 320);
      canvas.width = width * dpr;
      canvas.height = height * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

      const count = Math.min(48, Math.max(20, Math.floor((width * height) / 26000)));
      particles = Array.from({ length: count }, (_, idx) => ({
        x: Math.random() * width,
        y: Math.random() * height,
        vx: (Math.random() - 0.5) * 0.4,
        vy: (Math.random() - 0.5) * 0.4,
        r: 1.5 + Math.random() * 1.6,
        accent: idx % 3 === 0,
        phase: Math.random() * Math.PI * 2,
      }));
    };

    resize();
    window.addEventListener('resize', resize);

    const onMove = (e: MouseEvent) => {
      const rect = canvas.getBoundingClientRect();
      pointer.x = e.clientX - rect.left;
      pointer.y = e.clientY - rect.top;
    };
    const onLeave = () => {
      pointer.x = -9999;
      pointer.y = -9999;
    };
    window.addEventListener('mousemove', onMove, { passive: true });
    window.addEventListener('mouseleave', onLeave);

    let tick = 0;
    const render = () => {
      tick += 0.0065;
      ctx.clearRect(0, 0, width, height);

      // Subtle architectural wave vectors
      const waveColors = dark
        ? ['rgba(59, 68, 255, 0.16)', 'rgba(255, 255, 255, 0.06)']
        : ['rgba(0, 9, 242, 0.08)', 'rgba(0, 0, 0, 0.05)'];

      waveColors.forEach((stroke, idx) => {
        ctx.beginPath();
        ctx.strokeStyle = stroke;
        ctx.lineWidth = 1;
        const amp = 20 + idx * 14;
        const baseY = height * (0.36 + idx * 0.28);
        for (let x = 0; x <= width; x += 24) {
          const y = baseY + Math.sin(x * 0.004 + tick * (1.1 + idx * 0.35) + idx) * amp;
          if (x === 0) ctx.moveTo(x, y);
          else ctx.lineTo(x, y);
        }
        ctx.stroke();
      });

      // Gentle slowly rotating geometric arc around right focal region
      const cx = width * 0.78;
      const cy = height * 0.48;
      const radius = Math.min(width, height) * 0.36;
      ctx.beginPath();
      ctx.arc(cx, cy, radius, tick * 0.4, tick * 0.4 + Math.PI * 1.15);
      ctx.strokeStyle = dark ? 'rgba(154, 161, 255, 0.14)' : 'rgba(0, 9, 242, 0.10)';
      ctx.lineWidth = 1;
      ctx.stroke();

      // Kinetic particles + proximity lines
      for (let i = 0; i < particles.length; i++) {
        const p = particles[i];
        if (!prefersReduced) {
          p.x += p.vx;
          p.y += p.vy;
          if (p.x < 0 || p.x > width) p.vx *= -1;
          if (p.y < 0 || p.y > height) p.vy *= -1;

          const dx = pointer.x - p.x;
          const dy = pointer.y - p.y;
          const dist = Math.hypot(dx, dy);
          if (dist > 0 && dist < 150) {
            p.x -= (dx / dist) * 0.25;
            p.y -= (dy / dist) * 0.25;
          }
        }

        const pulse = 0.5 + 0.5 * Math.sin(tick * 3 + p.phase);
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.r, 0, Math.PI * 2);
        if (p.accent) {
          ctx.fillStyle = dark
            ? `rgba(100, 112, 255, ${0.35 + pulse * 0.3})`
            : `rgba(0, 9, 242, ${0.32 + pulse * 0.26})`;
        } else {
          ctx.fillStyle = dark
            ? `rgba(255, 255, 255, ${0.14 + pulse * 0.16})`
            : `rgba(10, 10, 10, ${0.14 + pulse * 0.16})`;
        }
        ctx.fill();

        for (let j = i + 1; j < particles.length; j++) {
          const q = particles[j];
          const d = Math.hypot(p.x - q.x, p.y - q.y);
          if (d < 130) {
            const alpha = (1 - d / 130) * (dark ? 0.14 : 0.08);
            ctx.beginPath();
            ctx.moveTo(p.x, p.y);
            ctx.lineTo(q.x, q.y);
            ctx.strokeStyle =
              p.accent || q.accent ? `rgba(0, 9, 242, ${alpha * 1.4})` : `rgba(10, 10, 10, ${alpha})`;
            ctx.lineWidth = 0.75;
            ctx.stroke();
          }
        }
      }

      if (!prefersReduced) {
        animId = requestAnimationFrame(render);
      }
    };

    render();

    return () => {
      cancelAnimationFrame(animId);
      window.removeEventListener('resize', resize);
      window.removeEventListener('mousemove', onMove);
      window.removeEventListener('mouseleave', onLeave);
    };
  }, [dark]);

  return (
    <div className={`pointer-events-none absolute inset-0 overflow-hidden ${className}`} aria-hidden="true">
      <div className="aurora-orb aurora-orb-cobalt" />
      <div className="aurora-orb aurora-orb-stone" />
      <canvas ref={canvasRef} className="absolute inset-0 h-full w-full" />
    </div>
  );
}
