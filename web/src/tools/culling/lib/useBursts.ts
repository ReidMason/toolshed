import { useQuery } from "@tanstack/react-query";

import { listBursts } from "@/api/sdk.gen";
import { burstsKey } from "@/tools/culling/lib/queryKeys";

export function useBursts() {
  return useQuery({
    queryKey: burstsKey,
    queryFn: async () => {
      const { data } = await listBursts({ throwOnError: true });
      return data.bursts;
    },
  });
}
