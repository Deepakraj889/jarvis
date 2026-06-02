export type AgentState = "idle" | "thinking" | "speaking" | "urgent";

export interface AgentStatus {
  mode: string;
  thinking: boolean;
  speaking: boolean;
  last_event: string;
  sphere_color: [number, number, number];
  sphere_intensity: number;
  ripple: boolean;
  trace_id: number;
}

export interface GPUInfo {
  capabilities: string[];
  selected: string;
  tier: number;
}

export interface Message {
  id: string;
  text: string;
  visual_card?: string;
  full_text?: string;
  priority: number;
  strategy: string;
  created_at: string;
}

export function stateColor(state: AgentState): string {
  switch (state) {
    case "thinking": return "#00bcd4";
    case "speaking": return "#ffd700";
    case "urgent":   return "#ff4444";
    default:         return "#4488ff";
  }
}
