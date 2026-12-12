export function clusterStatus(cluster: { done: boolean; rejected: boolean }): "Rejected" | "Done" | "Unreviewed" {
  if (cluster.rejected) return "Rejected";
  return cluster.done ? "Done" : "Unreviewed";
}

export function clusterStatusClass(cluster: { done: boolean; rejected: boolean }): string {
  if (cluster.rejected) return "text-rose-400";
  return cluster.done ? "text-emerald-400" : "text-slate-400";
}
