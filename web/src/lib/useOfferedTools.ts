import { useQuery } from "@tanstack/react-query";

import { listTools } from "@/api/sdk.gen";
import type { ToolManifest } from "@/lib/tool";
import { tools } from "@/lib/tools";

export function offeredTools(all: ToolManifest[], mounted: string[] | undefined): ToolManifest[] {
  return all.filter((tool) => !tool.optional || mounted?.includes(tool.id));
}

export function useOfferedTools(): ToolManifest[] {
  const { data } = useQuery({
    queryKey: ["tools"],
    queryFn: async () => {
      const { data } = await listTools({ throwOnError: true });
      return data.tools;
    },
    staleTime: Infinity,
  });
  return offeredTools(tools, data);
}
