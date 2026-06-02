import { useRef, useMemo, useEffect } from "react";
import { Canvas, useFrame, useThree } from "@react-three/fiber";
import { Environment, MeshTransmissionMaterial } from "@react-three/drei";
import * as THREE from "three";

interface Props {
  color: string;
  intensity: number;
  ripple: boolean;
  gpuTier: number;
}

function SphereMesh({ color, intensity }: Props) {
  const meshRef = useRef<THREE.Mesh>(null);
  const glowRef = useRef<THREE.Mesh>(null);
  const { size } = useThree();

  const parsedColor = useMemo(() => new THREE.Color(color), [color]);
  const hsl = useMemo(() => {
    const h: THREE.HSL = { h: 0, s: 0, l: 0 };
    parsedColor.getHSL(h);
    return h;
  }, [parsedColor]);

  const glowColor = useMemo(
    () => new THREE.Color().setHSL(hsl.h, hsl.s, Math.min(hsl.l + 0.3, 1)),
    [hsl.h, hsl.s, hsl.l],
  );

  const glowUniforms = useMemo(
    () => ({
      uColor: { value: glowColor },
      uIntensity: { value: intensity * 0.5 },
    }),
    [glowColor, intensity],
  );

  const glowMat = useMemo(() => {
    return new THREE.ShaderMaterial({
      uniforms: glowUniforms,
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
  }, [glowUniforms]);

  const rt = useMemo(
    () =>
      new THREE.WebGLRenderTarget(size.width, size.height, {
        type: THREE.HalfFloatType,
      }),
    [size.width, size.height],
  );

  const chromaUniforms = useMemo(
    () => ({
      tDiffuse: { value: null as unknown as THREE.Texture },
      uOffset: { value: 0.004 },
    }),
    [],
  );

  const chromaMat = useMemo(() => {
    return new THREE.ShaderMaterial({
      uniforms: chromaUniforms,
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
  }, [chromaUniforms]);

  const { gl, scene, camera } = useThree();
  const chromaScene = useMemo(() => new THREE.Scene(), []);
  const chromaCam = useMemo(() => new THREE.OrthographicCamera(-1, 1, 1, -1, 0, 1), []);
  const chromaQuad = useMemo(() => new THREE.Mesh(new THREE.PlaneGeometry(2, 2), chromaMat), [chromaMat]);

  useEffect(() => {
    chromaScene.add(chromaQuad);
  }, [chromaScene, chromaQuad]);

  useFrame(() => {
    if (meshRef.current) {
      meshRef.current.rotation.y += 0.005;
    }
    if (glowRef.current) {
      glowRef.current.rotation.y += 0.005;
    }

    gl.setRenderTarget(rt);
    gl.render(scene, camera);

    chromaUniforms.tDiffuse.value = rt.texture;
    gl.setRenderTarget(null);
    gl.render(chromaScene, chromaCam);
  });

  return (
    <group>
      <mesh ref={meshRef}>
        <sphereGeometry args={[1.2, 64, 64]} />
        <MeshTransmissionMaterial
          color={parsedColor}
          transmission={0.9}
          roughness={0.0}
          metalness={0.1}
          thickness={0.5}
          ior={1.5}
          envMapIntensity={intensity}
          clearcoat={0.1}
          clearcoatRoughness={0.2}
          side={THREE.DoubleSide}
        />
      </mesh>
      <mesh ref={glowRef} material={glowMat} scale={1.03}>
        <sphereGeometry args={[1.2, 64, 64]} />
      </mesh>
    </group>
  );
}

export default function ThreeSphere(props: Props) {
  return (
    <Canvas
      camera={{ position: [0, 0, 4], fov: 45 }}
      dpr={[1, 2]}
      gl={{
        alpha: true,
        antialias: true,
        toneMapping: THREE.ACESFilmicToneMapping,
        toneMappingExposure: 1,
      }}
      style={{ width: 200, height: 200 }}
    >
      <color attach="background" args={["#000000"]} />
      <ambientLight intensity={0.3} />
      <directionalLight position={[5, 5, 5]} intensity={1.5} />
      <directionalLight position={[-3, -2, -5]} intensity={0.8} color="#4488ff" />
      <SphereMesh {...props} />
      <Environment preset="city" />
    </Canvas>
  );
}
