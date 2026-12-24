const AGENT_ICON_GROUPS = [
  { key: "claude", match: ["claude code", "claude"] },
  { key: "codex", match: ["codex"] },
  { key: "hermes", match: ["hermes"] },
  { key: "qoder", match: ["qoder"] },
  { key: "cursor", match: ["cursor"] },
  { key: "antigravity", match: ["antigravity"] },
];

export function getEnvironmentIconType(item) {
  if (!item) return "program";
  if (item.type === "other") return "program";
  if (item.type !== "agent") return item.type || "program";

  const identity = `${item.variant || ""} ${item.name || ""}`.trim().toLowerCase();
  for (const group of AGENT_ICON_GROUPS) {
    if (group.match.some((keyword) => identity.includes(keyword))) {
      return group.key;
    }
  }
  return "agent";
}
