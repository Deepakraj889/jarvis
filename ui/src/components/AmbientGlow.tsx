import { useEffect, useRef } from "react";

interface Props {
  color: string;
}

export default function AmbientGlow({ color }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    let animId: number;
    let time = 0;

    function draw() {
      const w = canvas!.width;
      const h = canvas!.height;

      ctx.clearRect(0, 0, w, h);

      const breathe = 0.05 + Math.sin(time) * 0.03;
      time += 0.02;

      const topGrad = ctx.createLinearGradient(0, 0, 0, h * 0.3);
      topGrad.addColorStop(0, color + Math.round(breathe * 255).toString(16).padStart(2, "0"));
      topGrad.addColorStop(1, color + "00");
      ctx.fillStyle = topGrad;
      ctx.fillRect(0, 0, w, h * 0.3);

      const bottomGrad = ctx.createLinearGradient(0, h, 0, h * 0.7);
      bottomGrad.addColorStop(0, color + Math.round(breathe * 255).toString(16).padStart(2, "0"));
      bottomGrad.addColorStop(1, color + "00");
      ctx.fillStyle = bottomGrad;
      ctx.fillRect(0, h * 0.7, w, h * 0.3);

      animId = requestAnimationFrame(draw);
    }

    draw();
    return () => cancelAnimationFrame(animId);
  }, [color]);

  return (
    <canvas
      ref={canvasRef}
      className="ambient-glow"
    />
  );
}
