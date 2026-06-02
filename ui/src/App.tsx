import { useState, useEffect } from "react";
import { invoke } from "@tauri-apps/api/core";
import "./App.css";

type AgentState = "idle" | "thinking" | "speaking" | "urgent";

function App() {
  const [state, setState] = useState<AgentState>("idle");
  const [message, setMessage] = useState("");
  const [daemonStatus, setDaemonStatus] = useState("disconnected");

  useEffect(() => {
    invoke<string>("greet", { name: "Jarvis" }).then(setMessage);
    checkDaemon();
  }, []);

  async function checkDaemon() {
    try {
      const status = await invoke<string>("daemon_status");
      setDaemonStatus(status);
    } catch {
      setDaemonStatus("disconnected");
    }
  }

  function sphereColor(): string {
    switch (state) {
      case "thinking": return "#00bcd4";
      case "speaking": return "#ffd700";
      case "urgent":   return "#ff4444";
      default:         return "#4488ff";
    }
  }

  return (
    <div className="app">
      <div className="sphere" style={{ background: sphereColor() }}>
        <div className="sphere-glow" />
        <div className="sphere-core" />
      </div>
      <div className="status-bar">
        <span className="status-dot" data-state={daemonStatus} />
        <span>{daemonStatus}</span>
      </div>
      {message && <div className="message">{message}</div>}
    </div>
  );
}

export default App;
