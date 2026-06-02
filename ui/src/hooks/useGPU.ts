import { useState, useEffect } from "react";
import { invoke } from "@tauri-apps/api/core";
import { GPUInfo } from "../types";

export function useGPU(): GPUInfo {
  const [gpu, setGPU] = useState<GPUInfo>({
    capabilities: ["canvas2d"],
    selected: "canvas2d",
    tier: 1,
  });

  useEffect(() => {
    invoke<GPUInfo>("probe_gpu")
      .then(setGPU)
      .catch(() => {});
  }, []);

  return gpu;
}
