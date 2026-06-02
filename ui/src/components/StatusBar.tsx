interface Props {
  connected: boolean;
  agentState: string;
  messageCount: number;
}

export default function StatusBar({ connected, agentState, messageCount }: Props) {
  return (
    <div className="status-bar">
      <span
        className="status-dot"
        data-connected={connected}
        data-state={agentState}
      />
      <span className="status-text">
        {connected ? agentState : "disconnected"}
      </span>
      {messageCount > 0 && (
        <span className="msg-count">{messageCount}</span>
      )}
    </div>
  );
}
