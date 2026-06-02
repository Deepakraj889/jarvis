import { useState } from "react";
import { AgentState, stateColor } from "./types";
import Sphere from "./components/Sphere";
import Particles from "./components/Particles";
import AmbientGlow from "./components/AmbientGlow";
import StatusBar from "./components/StatusBar";
import CausalGraph from "./components/CausalGraph";
import { useGPU } from "./hooks/useGPU";
import { useAgent } from "./hooks/useAgent";
import { AttentionDetector } from "./components/AttentionDetector";
import "./App.css";

function App() {
  const gpu = useGPU();
  const agent = useAgent();
  const [state, setState] = useState<AgentState>("idle");
  const [input, setInput] = useState("");
  const [messages, setMessages] = useState<string[]>([]);

  const color = stateColor(state);

  function handleSend() {
    if (!input.trim()) return;
    setMessages((prev) => [...prev, input]);
    agent.sendCommand(input);
    setInput("");
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === "Enter") handleSend();
  }

  return (
    <div className="app">
      <AmbientGlow color={color} />

      <div className="sphere-container">
        <Sphere
          color={color}
          intensity={0.8}
          ripple={state === "speaking"}
          gpuTier={gpu.tier}
        />
        <Particles gpuTier={gpu.tier} color={color} />
      </div>

      <div className="controls">
        <div className="state-buttons">
          {(["idle", "thinking", "speaking", "urgent"] as AgentState[]).map((s) => (
            <button
              key={s}
              className={`state-btn ${state === s ? "active" : ""}`}
              onClick={() => setState(s)}
            >
              {s}
            </button>
          ))}
        </div>
      </div>

      <CausalGraph />

      <div className="chat">
        <div className="messages">
          {messages.map((msg, i) => (
            <div key={i} className="msg">{msg}</div>
          ))}
        </div>
        <div className="input-row">
          <input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Ask Jarvis..."
          />
          <button onClick={handleSend}>Send</button>
        </div>
      </div>

      <div style={{ position: "fixed", top: 12, right: 12, zIndex: 2 }}>
        <AttentionDetector />
      </div>

      <StatusBar
        connected={agent.connected}
        agentState={agent.status.mode}
        messageCount={0}
      />
    </div>
  );
}

export default App;
