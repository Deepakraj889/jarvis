import { useEffect, useRef, useState } from "react";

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
  const ctx = canvas.getContext("2d");
  if (!ctx) return;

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

async function renderThree(
  canvas: HTMLCanvasElement,
  color: string,
  intensity: number,
  _ripple: boolean,
) {
  const THREE = await import("three");

  const renderer = new THREE.WebGLRenderer({
    canvas,
    alpha: true,
    antialias: true,
  });
  renderer.setSize(canvas.width, canvas.height);
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
  renderer.toneMapping = THREE.ACESFilmicToneMapping;
  renderer.toneMappingExposure = 1;

  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(45, canvas.width / canvas.height, 0.1, 100);
  camera.position.set(0, 0, 4);

  const pmrem = new THREE.PMREMGenerator(renderer);
  const envScene = new THREE.Scene();
  const hemiLight = new THREE.HemisphereLight(0x443366, 0x223344, 1);
  envScene.add(hemiLight);
  for (let i = 0; i < 8; i++) {
    const theta = (i / 8) * Math.PI * 2;
    const phi = Math.sin(i * 1.3) * 0.5;
    const light = new THREE.DirectionalLight(
      new THREE.Color().setHSL(i / 8, 0.6, 0.5),
      0.5,
    );
    light.position.set(
      Math.cos(theta) * 10,
      phi * 10,
      Math.sin(theta) * 10,
    );
    envScene.add(light);
  }
  const envMap = pmrem.fromScene(envScene).texture;
  pmrem.dispose();

  const parsedColor = new THREE.Color(color);
  const hsl: { h: number; s: number; l: number } = { h: 0, s: 0, l: 0 };
  parsedColor.getHSL(hsl);

  const glowColor = new THREE.Color().setHSL(hsl.h, hsl.s, Math.min(hsl.l + 0.3, 1));

  const material = new THREE.MeshPhysicalMaterial({
    color: parsedColor,
    metalness: 0.0,
    roughness: 0.05,
    transmission: 0.92,
    thickness: 0.5,
    clearcoat: 0.1,
    clearcoatRoughness: 0.2,
    envMap,
    envMapIntensity: intensity,
    ior: 1.5,
    side: THREE.DoubleSide,
  });

  const geometry = new THREE.SphereGeometry(1.2, 64, 64);
  const mesh = new THREE.Mesh(geometry, material);
  scene.add(mesh);

  const glowMat = new THREE.ShaderMaterial({
    uniforms: {
      uColor: { value: glowColor },
      uIntensity: { value: intensity * 0.5 },
    },
    vertexShader: `
      varying vec3 vNormal;
      varying vec3 vPosition;
      void main() {
        vNormal = normalize(normalMatrix * normal);
        vPosition = (modelViewMatrix * vec4(position, 1.0)).xyz;
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform vec3 uColor;
      uniform float uIntensity;
      varying vec3 vNormal;
      varying vec3 vPosition;
      void main() {
        vec3 viewDir = normalize(-vPosition);
        float fresnel = 1.0 - abs(dot(viewDir, vNormal));
        fresnel = pow(fresnel, 3.0);
        gl_FragColor = vec4(uColor, fresnel * uIntensity);
      }
    `,
    transparent: true,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    side: THREE.FrontSide,
  });

  const glowMesh = new THREE.Mesh(geometry, glowMat);
  glowMesh.scale.setScalar(1.03);
  scene.add(glowMesh);

  const ambient = new THREE.AmbientLight(0x222244, 0.3);
  scene.add(ambient);
  const dirLight = new THREE.DirectionalLight(0xffffff, 1.5);
  dirLight.position.set(5, 5, 5);
  scene.add(dirLight);
  const backLight = new THREE.DirectionalLight(0x4488ff, 0.8);
  backLight.position.set(-3, -2, -5);
  scene.add(backLight);

  const chromaticRT = new THREE.WebGLRenderTarget(
    canvas.width,
    canvas.height,
    { type: THREE.HalfFloatType },
  );
  const chromaticScene = new THREE.Scene();
  const chromaticCam = new THREE.OrthographicCamera(-1, 1, 1, -1, 0, 1);

  const chromaMat = new THREE.ShaderMaterial({
    uniforms: {
      tDiffuse: { value: null },
      uOffset: { value: 0.004 },
    },
    vertexShader: `
      varying vec2 vUv;
      void main() {
        vUv = uv;
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform sampler2D tDiffuse;
      uniform float uOffset;
      varying vec2 vUv;
      void main() {
        float r = texture2D(tDiffuse, vUv + vec2(uOffset, 0.0)).r;
        float g = texture2D(tDiffuse, vUv).g;
        float b = texture2D(tDiffuse, vUv - vec2(uOffset, 0.0)).b;
        float a = texture2D(tDiffuse, vUv).a;
        gl_FragColor = vec4(r, g, b, a);
      }
    `,
  });

  const chromaQuad = new THREE.Mesh(
    new THREE.PlaneGeometry(2, 2),
    chromaMat,
  );
  chromaticScene.add(chromaQuad);

  let animId: number;

  function animate() {
    mesh.rotation.y += 0.005;
    glowMesh.rotation.y += 0.005;

    renderer.setRenderTarget(chromaticRT);
    renderer.render(scene, camera);

    chromaMat.uniforms.tDiffuse.value = chromaticRT.texture;
    renderer.setRenderTarget(null);
    renderer.render(chromaticScene, chromaticCam);
    renderer.setRenderTarget(chromaticRT);
    renderer.render(scene, camera);

    animId = requestAnimationFrame(animate);
  }

  animate();

  return () => {
    cancelAnimationFrame(animId);
    renderer.dispose();
    geometry.dispose();
    material.dispose();
    glowMat.dispose();
    chromaMat.dispose();
    chromaticRT.dispose();
  };
}

export default function Sphere({ color, intensity, ripple, gpuTier }: Props) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [threeReady, setThreeReady] = useState(false);
  const [threeChecked, setThreeChecked] = useState(false);

  useEffect(() => {
    let cancelled = false;
    import("three")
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

    if (threeChecked && threeReady && gpuTier >= 1) {
      let cleanup: (() => void) | undefined;
      renderThree(canvas, color, intensity, ripple).then((fn) => {
        cleanup = fn;
      });
      return () => {
        cleanup?.();
      };
    }

    return renderCanvas2D(canvas, color, intensity, ripple, gpuTier);
  }, [color, intensity, ripple, gpuTier, threeReady, threeChecked]);

  return (
    <canvas
      ref={canvasRef}
      width={300}
      height={300}
      style={{ width: 200, height: 200 }}
    />
  );
}
