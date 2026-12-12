export function clusterStatus(cluster: { done: boolean; rejected: boolean }): "Rejected" | "Done" | "Unreviewed" {
  if (cluster.rejected) return "Rejected";
  return cluster.done ? "Done" : "Unreviewed";
}
