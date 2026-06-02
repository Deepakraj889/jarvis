import { useEffect, useRef } from "react";

interface Props {
  gpuTier: number;
  color: string;
}

export default function Particles({ gpuTier, color }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  function initWebGL2(canvas: HTMLCanvasElement, color: string) {
    const ctx = canvas.getContext("webgl2");
    if (!ctx) return false;
    const gl: WebGL2RenderingContext = ctx;

    const count = 500;

    const vsSrc = `#version 300 es
      in vec2 a_position;
      in float a_size;
      in vec3 a_color;
      out vec3 v_color;
      uniform vec2 u_resolution;
      void main() {
        vec2 pos = a_position / u_resolution * 2.0 - 1.0;
        pos.y *= -1.0;
        gl_Position = vec4(pos, 0.0, 1.0);
        gl_PointSize = a_size;
        v_color = a_color;
      }
    `;

    const fsSrc = `#version 300 es
      precision highp float;
      in vec3 v_color;
      out vec4 outColor;
      void main() {
        float d = length(gl_PointCoord - vec2(0.5));
        if (d > 0.5) discard;
        float alpha = 1.0 - smoothstep(0.0, 0.5, d);
        outColor = vec4(v_color, alpha * 0.4);
      }
    `;

    function compileShader(src: string, type: number) {
      const s = gl.createShader(type)!;
      gl.shaderSource(s, src);
      gl.compileShader(s);
      return s;
    }

    const vs = compileShader(vsSrc, gl.VERTEX_SHADER);
    const fs = compileShader(fsSrc, gl.FRAGMENT_SHADER);
    const program = gl.createProgram()!;
    gl.attachShader(program, vs);
    gl.attachShader(program, fs);
    gl.linkProgram(program);
    gl.useProgram(program);

    const positions = new Float32Array(count * 2);
    const sizes = new Float32Array(count);
    const colors = new Float32Array(count * 3);
    const velocities = new Float32Array(count * 2);

    const [r, g, b] = hexToRgb(color);
    for (let i = 0; i < count; i++) {
      positions[i * 2] = Math.random() * canvas.width;
      positions[i * 2 + 1] = Math.random() * canvas.height;
      sizes[i] = Math.random() * 3 + 1;
      colors[i * 3] = r; colors[i * 3 + 1] = g; colors[i * 3 + 2] = b;
      velocities[i * 2] = (Math.random() - 0.5) * 0.6;
      velocities[i * 2 + 1] = (Math.random() - 0.5) * 0.6;
    }

    const posBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
    gl.bufferData(gl.ARRAY_BUFFER, positions, gl.DYNAMIC_DRAW);
    const posLoc = gl.getAttribLocation(program, "a_position");
    gl.enableVertexAttribArray(posLoc);
    gl.vertexAttribPointer(posLoc, 2, gl.FLOAT, false, 0, 0);

    const sizeBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, sizeBuf);
    gl.bufferData(gl.ARRAY_BUFFER, sizes, gl.STATIC_DRAW);
    const sizeLoc = gl.getAttribLocation(program, "a_size");
    gl.enableVertexAttribArray(sizeLoc);
    gl.vertexAttribPointer(sizeLoc, 1, gl.FLOAT, false, 0, 0);

    const colorBuf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, colorBuf);
    gl.bufferData(gl.ARRAY_BUFFER, colors, gl.STATIC_DRAW);
    const colorLoc = gl.getAttribLocation(program, "a_color");
    gl.enableVertexAttribArray(colorLoc);
    gl.vertexAttribPointer(colorLoc, 3, gl.FLOAT, false, 0, 0);

    const resLoc = gl.getUniformLocation(program, "u_resolution");
    gl.uniform2f(resLoc, canvas.width, canvas.height);

    function animate() {
      for (let i = 0; i < count; i++) {
        positions[i * 2] += velocities[i * 2];
        positions[i * 2 + 1] += velocities[i * 2 + 1];
        if (positions[i * 2] < 0 || positions[i * 2] > canvas.width) velocities[i * 2] *= -1;
        if (positions[i * 2 + 1] < 0 || positions[i * 2 + 1] > canvas.height) velocities[i * 2 + 1] *= -1;
      }
      gl.bindBuffer(gl.ARRAY_BUFFER, posBuf);
      gl.bufferSubData(gl.ARRAY_BUFFER, 0, positions);

      gl.clearColor(0, 0, 0, 0);
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.drawArrays(gl.POINTS, 0, count);

      requestAnimationFrame(animate);
    }
    animate();

    return true;
  }

  function initCanvas2D(canvas: HTMLCanvasElement, color: string) {
    const ctx = canvas.getContext("2d")!;
    const count = Math.min(50, gpuTier >= 2 ? 100 : 50);
    const particles: Array<{x: number; y: number; vx: number; vy: number; s: number}> = [];
    for (let i = 0; i < count; i++) {
      particles.push({
        x: Math.random() * canvas.width,
        y: Math.random() * canvas.height,
        vx: (Math.random() - 0.5) * 0.5,
        vy: (Math.random() - 0.5) * 0.5,
        s: Math.random() * 2 + 0.5,
      });
    }

    function animate() {
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      for (const p of particles) {
        p.x += p.vx; p.y += p.vy;
        if (p.x < 0 || p.x > canvas.width) p.vx *= -1;
        if (p.y < 0 || p.y > canvas.height) p.vy *= -1;
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.s, 0, Math.PI * 2);
        ctx.fillStyle = color;
        ctx.globalAlpha = 0.3;
        ctx.fill();
        ctx.globalAlpha = 1;
      }
      requestAnimationFrame(animate);
    }
    animate();
  }

  function hexToRgb(hex: string): [number, number, number] {
    const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex);
    return result
      ? [parseInt(result[1], 16) / 255, parseInt(result[2], 16) / 255, parseInt(result[3], 16) / 255]
      : [0.2, 0.6, 1.0];
  }

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    canvas.width = 300; canvas.height = 300;

    if (gpuTier >= 2) {
      if (!initWebGL2(canvas, color)) {
        initCanvas2D(canvas, color);
      }
    } else {
      initCanvas2D(canvas, color);
    }
  }, [gpuTier, color]);

  return <canvas ref={canvasRef} className="particles" />;
}
