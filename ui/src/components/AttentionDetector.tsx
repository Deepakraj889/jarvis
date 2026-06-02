import { useState, useEffect, useCallback, useRef } from "react";

type AttentionState = "active" | "busy" | "away" | "idle";

interface AttentionInfo {
  state: AttentionState;
  idleMinutes: number;
}

function useAttention(): AttentionInfo {
  const [idleSeconds, setIdleSeconds] = useState(0);
  const [windowFocused, setWindowFocused] = useState(true);
  const lastActivity = useRef(Date.now());

  const resetIdle = useCallback(() => {
    lastActivity.current = Date.now();
    setIdleSeconds(0);
  }, []);

  useEffect(() => {
    const handleActivity = () => resetIdle();
    const handleKeyDown = () => resetIdle();

    window.addEventListener("mousemove", handleActivity);
    window.addEventListener("mousedown", handleActivity);
    window.addEventListener("keydown", handleKeyDown);
    window.addEventListener("scroll", handleActivity);
    window.addEventListener("touchstart", handleActivity);

    const handleFocus = () => {
      setWindowFocused(true);
      resetIdle();
    };
    const handleBlur = () => {
      setWindowFocused(false);
    };

    window.addEventListener("focus", handleFocus);
    window.addEventListener("blur", handleBlur);

    return () => {
      window.removeEventListener("mousemove", handleActivity);
      window.removeEventListener("mousedown", handleActivity);
      window.removeEventListener("keydown", handleKeyDown);
      window.removeEventListener("scroll", handleActivity);
      window.removeEventListener("touchstart", handleActivity);
      window.removeEventListener("focus", handleFocus);
      window.removeEventListener("blur", handleBlur);
    };
  }, [resetIdle]);

  useEffect(() => {
    const interval = setInterval(() => {
      const elapsed = (Date.now() - lastActivity.current) / 1000;
      setIdleSeconds(Math.floor(elapsed));
    }, 1000);
    return () => clearInterval(interval);
  }, []);

  let state: AttentionState;
  if (!windowFocused) {
    state = idleSeconds > 60 ? "away" : "idle";
  } else if (idleSeconds < 30) {
    state = "active";
  } else if (idleSeconds < 120) {
    state = "busy";
  } else if (idleSeconds < 300) {
    state = "idle";
  } else {
    state = "away";
  }

  return { state, idleMinutes: Math.floor(idleSeconds / 60) };
}

function AttentionDetector() {
  const { state, idleMinutes } = useAttention();

  const colorMap: Record<AttentionState, string> = {
    active: "#4caf50",
    busy: "#ff9800",
    idle: "#9e9e9e",
    away: "#f44336",
  };

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        gap: 6,
        fontSize: 11,
        color: "#666",
      }}
    >
      <span
        style={{
          width: 6,
          height: 6,
          borderRadius: "50%",
          backgroundColor: colorMap[state],
          transition: "background-color 0.3s",
        }}
      />
      <span>{state}</span>
      {idleMinutes > 0 && (
        <span style={{ color: "#888" }}>({idleMinutes}m idle)</span>
      )}
    </div>
  );
}

export { useAttention, AttentionDetector };
