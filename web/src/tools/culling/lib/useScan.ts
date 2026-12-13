import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";

import { getScanStatus, scanIncoming } from "@/api/sdk.gen";
import { burstsKey } from "@/tools/culling/lib/queryKeys";

const scanKey = ["culling", "scan"];
const pollMs = 1000;

export function useScan() {
  const queryClient = useQueryClient();
  const status = useQuery({
    queryKey: scanKey,
    queryFn: async () => (await getScanStatus({ throwOnError: true })).data,
    refetchInterval: (query) => (query.state.data?.state === "running" ? pollMs : false),
  });
  const start = useMutation({
    mutationFn: async () => (await scanIncoming({ throwOnError: true })).data,
    onSuccess: (data) => queryClient.setQueryData(scanKey, data),
  });

  const state = status.data?.state;
  const wasRunning = useRef(false);
  useEffect(() => {
    if (wasRunning.current && state !== "running") void queryClient.resetQueries({ queryKey: burstsKey });
    wasRunning.current = state === "running";
  }, [state, queryClient]);

  return {
    status: status.data,
    scanning: start.isPending || state === "running",
    startFailed: start.isError,
    start: () => start.mutate(),
  };
}

export type Scan = ReturnType<typeof useScan>;
