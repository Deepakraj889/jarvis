import { useEffect, useRef } from "react";

interface Props {
  gpuTier: number;
  color: string;
}

export default function Particles({ gpuTier, color }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const particlesRef = useRef<Array<{ x: number; y: number; vx: number; vy: number; size: number }>>([]);

  const count = gpuTier >= 3 ? 200 : gpuTier >= 2 ? 50 : 0;

  useEffect(() => {
    if (count === 0) return;
    const particles = [];
    for (let i = 0; i < count; i++) {
      particles.push({
        x: Math.random() * 300,
        y: Math.random() * 300,
        vx: (Math.random() - 0.5) * 0.5,
        vy: (Math.random() - 0.5) * 0.5,
        size: Math.random() * 2 + 0.5,
      });
    }
    particlesRef.current = particles;
  }, [count]);

  useEffect(() => {
    if (count === 0) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    let animId: number;

    function draw() {
      ctx.clearRect(0, 0, 300, 300);

      for (const p of particlesRef.current) {
        p.x += p.vx;
        p.y += p.vy;
        if (p.x < 0 || p.x > 300) p.vx *= -1;
        if (p.y < 0 || p.y > 300) p.vy *= -1;

        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        ctx.fillStyle = color;
        ctx.globalAlpha = 0.4;
        ctx.fill();
        ctx.globalAlpha = 1;
      }

      animId = requestAnimationFrame(draw);
    }

    draw();
    return () => cancelAnimationFrame(animId);
  }, [count, color]);

  if (count === 0) return null;

  return (
    <canvas
      ref={canvasRef}
      width={300}
      height={300}
      className="particles"
    />
  );
}
