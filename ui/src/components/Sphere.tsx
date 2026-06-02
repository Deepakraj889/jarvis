import { useEffect, useRef, useState, lazy, Suspense } from "react";

interface Props {
  color: string;
  intensity: number;
  ripple: boolean;
  gpuTier: number;
}

function renderCanvas2D(
  canvas: HTMLCanvasElement,
  color: string,
  _intensity: number,
  ripple: boolean,
  gpuTier: number,
) {
  const ctx = canvas.getContext("2d")!;

  let animId: number;
  let angle = 0;

  function draw() {
    const w = canvas.width;
    const h = canvas.height;
    const cx = w / 2;
    const cy = h / 2;
    const r = Math.min(w, h) * 0.35;

    ctx.clearRect(0, 0, w, h);

    const gradient = ctx.createRadialGradient(cx, cy, 0, cx, cy, r);
    gradient.addColorStop(0, color);
    gradient.addColorStop(0.6, color + "aa");
    gradient.addColorStop(1, color + "00");

    ctx.beginPath();
    ctx.arc(cx, cy, r, 0, Math.PI * 2);
    ctx.fillStyle = gradient;
    ctx.fill();

    if (gpuTier >= 2) {
      ctx.beginPath();
      ctx.arc(cx - r * 0.2, cy - r * 0.2, r * 0.5, 0, Math.PI * 2);
      ctx.fillStyle = "rgba(255,255,255,0.15)";
      ctx.fill();
    }

    const glow = ctx.createRadialGradient(cx, cy, r * 0.5, cx, cy, r * 2);
    glow.addColorStop(0, color + "33");
    glow.addColorStop(1, color + "00");
    ctx.beginPath();
    ctx.arc(cx, cy, r * 2, 0, Math.PI * 2);
    ctx.fillStyle = glow;
    ctx.fill();

    if (ripple) {
      for (let i = 0; i < 3; i++) {
        const phase = (angle + i * Math.PI * 0.5) % (Math.PI * 2);
        const rr = r + Math.sin(phase) * 10;
        ctx.beginPath();
        ctx.arc(cx, cy, rr, 0, Math.PI * 2);
        ctx.strokeStyle = color + "44";
        ctx.lineWidth = 2;
        ctx.stroke();
      }
      angle += 0.05;
    }

    animId = requestAnimationFrame(draw);
  }

  draw();
  return () => cancelAnimationFrame(animId);
}

const LazySphere = lazy(() => import("./ThreeSphere"));

export default function Sphere(props: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [threeReady, setThreeReady] = useState(false);
  const [threeChecked, setThreeChecked] = useState(false);

  useEffect(() => {
    let cancelled = false;
    Promise.all([
      import("three"),
      import("@react-three/fiber"),
      import("@react-three/drei"),
    ])
      .then(() => {
        if (!cancelled) setThreeReady(true);
      })
      .catch(() => {
        if (!cancelled) setThreeReady(false);
      })
      .finally(() => {
        if (!cancelled) setThreeChecked(true);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    if (threeChecked && threeReady && props.gpuTier >= 1) {
      return;
    }

    return renderCanvas2D(canvas, props.color, props.intensity, props.ripple, props.gpuTier);
  }, [props.color, props.intensity, props.ripple, props.gpuTier, threeReady, threeChecked]);

  if (threeChecked && threeReady && props.gpuTier >= 1) {
    return (
      <Suspense fallback={<canvas ref={canvasRef} width={300} height={300} style={{ width: 200, height: 200 }} />}>
        <LazySphere {...props} />
      </Suspense>
    );
  }

  return (
    <canvas
      ref={canvasRef}
      width={300}
      height={300}
      style={{ width: 200, height: 200 }}
    />
  );
}
