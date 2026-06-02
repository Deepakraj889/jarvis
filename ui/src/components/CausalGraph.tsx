import { useEffect, useRef, useState } from "react";

interface Node {
  id: number;
  label: string;
  type: "event" | "decision" | "tool";
  status: "success" | "partial" | "failure";
}

interface Edge {
  from: number;
  to: number;
  label: string;
}

export default function CausalGraph() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [nodes] = useState<Node[]>([]);
  const [edges] = useState<Edge[]>([]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = "#444";
    ctx.font = "12px sans-serif";
    ctx.textAlign = "center";

    if (nodes.length === 0) {
      ctx.fillText("No events yet", canvas.width / 2, canvas.height / 2);
      return;
    }

    const layerHeight = canvas.height / Math.max(nodes.length, 1);

    for (const edge of edges) {
      const fromNode = nodes.find((n) => n.id === edge.from);
      const toNode = nodes.find((n) => n.id === edge.to);
      if (!fromNode || !toNode) continue;

      const fromIdx = nodes.indexOf(fromNode);
      const toIdx = nodes.indexOf(toNode);

      ctx.beginPath();
      ctx.moveTo(40, fromIdx * layerHeight + layerHeight / 2);
      ctx.lineTo(canvas.width - 40, toIdx * layerHeight + layerHeight / 2);
      ctx.strokeStyle = "#555";
      ctx.stroke();
    }

    for (const node of nodes) {
      const idx = nodes.indexOf(node);
      const y = idx * layerHeight + layerHeight / 2;

      ctx.beginPath();
      ctx.arc(40, y, 8, 0, Math.PI * 2);
      switch (node.status) {
        case "success": ctx.fillStyle = "#4caf50"; break;
        case "partial": ctx.fillStyle = "#ff9800"; break;
        case "failure": ctx.fillStyle = "#f44336"; break;
      }
      ctx.fill();

      ctx.fillStyle = "#ccc";
      ctx.textAlign = "left";
      ctx.fillText(node.label, 56, y + 4);
    }
  }, [nodes, edges]);

  return (
    <div className="causal-graph">
      <canvas ref={canvasRef} width={360} height={200} />
    </div>
  );
}
