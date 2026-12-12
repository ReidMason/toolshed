import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { createCamera, listCameras, renameCamera } from "@/api/sdk.gen";
import type { Camera } from "@/api/types.gen";
import { camerasKey } from "@/tools/camera-ingester/lib/queryKeys";

const inputClass = "min-h-11 min-w-0 flex-1 rounded-md border border-slate-700 bg-slate-900 px-3 text-slate-100";
const buttonClass = "min-h-11 rounded-md bg-slate-800 px-4 text-slate-100 hover:bg-slate-700 disabled:opacity-50";

export function useCameras() {
  return useQuery({
    queryKey: camerasKey,
    queryFn: async () => {
      const { data } = await listCameras({ throwOnError: true });
      return data;
    },
  });
}

function RenameCamera({ camera }: { camera: Camera }) {
  const queryClient = useQueryClient();
  const [name, setName] = useState(camera.name);
  const rename = useMutation({
    mutationFn: async () => {
      await renameCamera({ path: { id: camera.id }, body: { name }, throwOnError: true });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: camerasKey }),
  });
  const unchanged = name.trim() === camera.name || name.trim() === "";

  return (
    <form
      className="flex gap-2 px-4 py-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (!unchanged) rename.mutate();
      }}
    >
      <input aria-label={`Name of ${camera.name}`} value={name} onChange={(event) => setName(event.target.value)} className={inputClass} />
      <button type="submit" disabled={unchanged || rename.isPending} className={buttonClass}>
        Rename
      </button>
    </form>
  );
}

export function CamerasPanel() {
  const queryClient = useQueryClient();
  const { data, error, isPending } = useCameras();
  const [name, setName] = useState("");
  const create = useMutation({
    mutationFn: async () => {
      await createCamera({ body: { name }, throwOnError: true });
    },
    onSuccess: async () => {
      setName("");
      await queryClient.invalidateQueries({ queryKey: camerasKey });
    },
  });

  return (
    <section aria-labelledby="cameras" className="flex flex-col gap-3">
      <h2 id="cameras" className="text-sm font-semibold uppercase tracking-wide text-slate-300">
        Cameras
      </h2>
      {isPending && <p className="text-slate-400">Loading</p>}
      {error && <p className="text-red-400">Backend unavailable</p>}
      {data && data.length > 0 && (
        <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
          {data.map((camera) => (
            <li key={camera.id}>
              <RenameCamera camera={camera} />
            </li>
          ))}
        </ul>
      )}
      <form
        className="flex gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          if (name.trim()) create.mutate();
        }}
      >
        <input aria-label="New Camera name" placeholder="New Camera name" value={name} onChange={(event) => setName(event.target.value)} className={inputClass} />
        <button type="submit" disabled={!name.trim() || create.isPending} className={buttonClass}>
          Add Camera
        </button>
      </form>
    </section>
  );
}

export const unlabelled = "";
export const newCamera = "new";

export function CameraSelect({
  id,
  value,
  onChange,
  cameras,
  allowNew = false,
}: {
  id: string;
  value: string;
  onChange: (value: string) => void;
  cameras: Camera[];
  allowNew?: boolean;
}) {
  return (
    <select id={id} value={value} onChange={(event) => onChange(event.target.value)} className={inputClass}>
      <option value={unlabelled}>Unlabelled</option>
      {cameras.map((camera) => (
        <option key={camera.id} value={camera.id}>
          {camera.name}
        </option>
      ))}
      {allowNew && <option value={newCamera}>New Camera...</option>}
    </select>
  );
}
