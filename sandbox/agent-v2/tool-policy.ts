import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";

// No built-in or globally discovered tool is permitted to execute.
export default function (pi: ExtensionAPI) {
  pi.on("session_start", async () => { await pi.setActiveTools([]); });
  pi.on("tool_call", event => {
    if (event.toolName !== "sandbox_exec") {
      return { block: true, reason: "Only the benchmark sandbox tool is allowed" };
    }
  });
}
