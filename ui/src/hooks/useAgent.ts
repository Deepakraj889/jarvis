import { useState, useEffect, useCallback } from "react";
import { AgentStatus } from "../types";

export function useAgent() {
  const [status, setStatus] = useState<AgentStatus>({
    mode: "idle",
    thinking: false,
    speaking: false,
    last_event: "",
    sphere_color: [0.2, 0.6, 1.0],
    sphere_intensity: 0.8,
    ripple: false,
    trace_id: 0,
  });

  const [connected, setConnected] = useState(false);

  useEffect(() => {
    const ws = new WebSocket("ws://localhost:9876");
    ws.onopen = () => setConnected(true);
    ws.onclose = () => setConnected(false);
    ws.onmessage = (ev) => {
      try {
        const data = JSON.parse(ev.data);
        if (data.type === "state_update") {
          setStatus(data.state || data);
        }
      } catch {}
    };
    return () => ws.close();
  }, []);

  const sendCommand = useCallback((cmd: string) => {
    fetch("http://localhost:9877/command", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ command: cmd }),
    }).catch(() => {});
  }, []);

  return { status, connected, sendCommand };
}
