import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { FolderUp } from "lucide-react";
import { useRef, useState } from "react";

import { createCamera, identifyCamera, listImports } from "@/api/sdk.gen";
import { CameraSelect, CamerasPanel, newCamera, unlabelled, useCameras } from "@/tools/camera-ingester/CamerasPanel";
import { ImportStats, ImportSummary, StatusBadge } from "@/tools/camera-ingester/ImportSummary";
import { type CardFile, type DropEntry, collectDropped, pickedCardFiles } from "@/tools/camera-ingester/lib/cardFiles";
import { splitCard } from "@/tools/camera-ingester/lib/classify";
import { exifHeadBytes, firstPhoto, layoutSignature } from "@/tools/camera-ingester/lib/cameras";
import { type FileProgress, filePercent, overallPercent } from "@/tools/camera-ingester/lib/progress";
import { camerasKey, importsKey } from "@/tools/camera-ingester/lib/queryKeys";
import { ImportRefusedError, uploadCard } from "@/tools/camera-ingester/lib/uploadCard";

type Upload = { paths: string[]; files: FileProgress[]; current: number };

function ProgressBar({ label, percent }: { label: string; percent: number }) {
  return (
    <progress
      value={percent}
      max={100}
      aria-label={label}
      className="h-1.5 w-full overflow-hidden rounded-full [&::-moz-progress-bar]:bg-sky-500 [&::-webkit-progress-bar]:bg-slate-800 [&::-webkit-progress-value]:bg-sky-500"
    />
  );
}

function UploadProgress({ upload }: { upload: Upload }) {
  const { paths, files, current } = upload;
  const finished = files.filter((f) => f.loaded >= f.size).length;
  return (
    <div className="flex w-full min-w-0 flex-col gap-3 text-left">
      <div className="flex flex-col gap-1">
        <ProgressBar label="Import progress" percent={overallPercent(files)} />
        <p className="text-sm tabular-nums text-slate-400">
          {finished} of {files.length} Media · {overallPercent(files)}%
        </p>
      </div>
      <div className="flex min-w-0 flex-col gap-1">
        <p title={paths[current]} className="truncate text-sm text-slate-300">
          {paths[current]}
        </p>
        <ProgressBar label="Current file progress" percent={filePercent(files[current])} />
      </div>
    </div>
  );
}

function useImports() {
  return useQuery({
    queryKey: importsKey,
    queryFn: async () => {
      const { data } = await listImports({ throwOnError: true });
      return data;
    },
  });
}

function CompletedSummary({ id }: { id: string }) {
  const imp = useImports().data?.find((i) => i.id === id);
  if (!imp) return null;
  return (
    <div className="flex w-full min-w-0 flex-col gap-2 text-left">
      <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-300">Import summary</h2>
      <ImportSummary imp={imp} />
      <Link to="/camera-ingester/$id" params={{ id }} className="flex min-h-11 items-center text-sky-400 hover:underline">
        View Import
      </Link>
    </div>
  );
}

interface StagedCard {
  files: CardFile[];
  signature: string;
  cameraId: string;
  newName: string;
}

async function identify(files: CardFile[], signature: string): Promise<string> {
  const photo = firstPhoto(files);
  const { data } = await identifyCamera({ query: { layoutSignature: signature }, body: photo?.file.slice(0, exifHeadBytes) });
  return data?.camera?.id ?? unlabelled;
}

function CardPicker() {
  const interrupted = useImports().data?.find((imp) => imp.status === "importing");
  const queryClient = useQueryClient();
  const input = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const [importAnyway, setImportAnyway] = useState(false);
  const [progress, setProgress] = useState<Upload | null>(null);
  const [staged, setStaged] = useState<StagedCard | null>(null);
  const { data: cameras = [] } = useCameras();
  const stagedSplit = staged ? splitCard(staged.files) : null;
  const stagedMedia = stagedSplit?.media.length ?? 0;
  const stagedIgnored = stagedSplit?.ignored.length ?? 0;

  const run = useMutation({
    mutationFn: async (card: StagedCard) => {
      let cameraId = card.cameraId;
      if (cameraId === newCamera) {
        const { data } = await createCamera({ body: { name: card.newName }, throwOnError: true });
        cameraId = data.id;
      }
      const { media: files, ignored } = splitCard(card.files);
      const sizes = files.map(({ file }) => ({ size: file.size, loaded: 0 }));
      const paths = files.map(({ path }) => path);
      setProgress({ paths, files: sizes, current: 0 });
      const label = { cameraId: cameraId || undefined, layoutSignature: card.signature };
      return uploadCard(
        files,
        ignored,
        label,
        (index, loaded) => {
          sizes[index] = { ...sizes[index], loaded };
          setProgress({ paths, files: [...sizes], current: index });
        },
        { importAnyway },
      );
    },
    onSuccess: () => setStaged(null),
    onSettled: async () => {
      setProgress(null);
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: importsKey }),
        queryClient.invalidateQueries({ queryKey: camerasKey }),
      ]);
    },
  });

  const start = async (files: CardFile[]) => {
    if (files.length === 0) return;
    const signature = layoutSignature(files);
    if (interrupted) {
      run.mutate({ files, signature, cameraId: unlabelled, newName: "" });
      return;
    }
    setStaged({ files, signature, cameraId: unlabelled, newName: "" });
    const cameraId = await identify(files, signature).catch(() => unlabelled);
    setStaged((current) => (current?.files === files ? { ...current, cameraId } : current));
  };

  const onDrop = async (items: DataTransferItemList) => {
    const entries = [...items].flatMap((item) => item.webkitGetAsEntry() ?? []) as unknown as DropEntry[];
    await start(await collectDropped(entries));
  };

  return (
    <div
      onDragOver={(event) => {
        event.preventDefault();
        setDragging(true);
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={(event) => {
        event.preventDefault();
        setDragging(false);
        if (!run.isPending) void onDrop(event.dataTransfer.items);
      }}
      className={`flex min-w-0 flex-col items-center gap-4 rounded-lg border-2 border-dashed px-6 py-10 text-center transition-colors ${
        dragging ? "border-sky-400 bg-sky-400/10" : "border-slate-700"
      }`}
    >
      <FolderUp className="h-8 w-8 text-slate-500" aria-hidden />
      <p className="text-slate-300">Drop the card folder here to import its photos and videos</p>
      <button
        type="button"
        disabled={run.isPending}
        onClick={() => input.current?.click()}
        className="min-h-11 rounded-md bg-sky-600 px-5 font-medium text-white hover:bg-sky-500 disabled:opacity-50"
      >
        {run.isPending ? "Importing" : "Choose card folder"}
      </button>
      <label className="flex min-h-11 items-center gap-2 text-sm text-slate-300">
        <input
          type="checkbox"
          className="h-11 w-11 accent-sky-500"
          checked={importAnyway}
          disabled={run.isPending}
          onChange={(event) => setImportAnyway(event.target.checked)}
        />
        Import anyway (re-import Media already stored)
      </label>
      <input
        ref={input}
        type="file"
        webkitdirectory=""
        hidden
        onChange={(event) => {
          if (event.target.files) void start(pickedCardFiles(event.target.files));
          event.target.value = "";
        }}
      />
      {interrupted && !run.isPending && (
        <p role="status" className="text-amber-300">
          An Import is incomplete
          {interrupted.failedCount > 0 ? ` with ${interrupted.failedCount} failed Media` : ""}. Choose the same card
          folder again to resume it; its Camera is kept and verified Media is skipped; failed Media is retried.
        </p>
      )}
      {staged && !run.isPending && (
        <form
          className="flex w-full flex-col gap-3 text-left"
          onSubmit={(event) => {
            event.preventDefault();
            run.mutate(staged);
          }}
        >
          <p className="text-sm text-slate-400">
            {stagedMedia} Media found on the card
            {stagedIgnored > 0 ? `, ${stagedIgnored} ignored files (thumbnails, proxies, unsupported)` : ""}.
          </p>
          <label htmlFor="import-camera" className="text-sm text-slate-300">
            Camera
          </label>
          <CameraSelect
            id="import-camera"
            value={staged.cameraId}
            cameras={cameras}
            allowNew
            onChange={(cameraId) => setStaged({ ...staged, cameraId })}
          />
          {staged.cameraId === newCamera && (
            <input
              aria-label="Name for this Import's Camera"
              placeholder="New Camera name"
              value={staged.newName}
              onChange={(event) => setStaged({ ...staged, newName: event.target.value })}
              className="min-h-11 rounded-md border border-slate-700 bg-slate-900 px-3 text-slate-100"
            />
          )}
          <div className="flex gap-2">
            <button
              type="submit"
              disabled={stagedMedia === 0 || (staged.cameraId === newCamera && !staged.newName.trim())}
              className="min-h-11 rounded-md bg-sky-600 px-5 font-medium text-white hover:bg-sky-500 disabled:opacity-50"
            >
              Import
            </button>
            <button
              type="button"
              onClick={() => setStaged(null)}
              className="min-h-11 rounded-md bg-slate-800 px-4 text-slate-100 hover:bg-slate-700"
            >
              Cancel
            </button>
          </div>
        </form>
      )}
      {progress && <UploadProgress upload={progress} />}
      {run.error instanceof ImportRefusedError && <p className="text-red-400">{run.error.message}</p>}
      {run.data && run.data.failed.length > 0 && (
        <p className="text-red-400">
          {run.data.failed.length} Media failed verification, so the Import is incomplete. Choose the card folder again to retry them. Do not format the card.
        </p>
      )}
      {run.data && <CompletedSummary id={run.data.id} />}
      {run.isError && !(run.error instanceof ImportRefusedError) && (
        <p className="text-red-400">Import interrupted. Choose the card folder again to resume where it stopped.</p>
      )}
    </div>
  );
}

function ImportList() {
  const { data, error, isPending } = useImports();

  return (
    <section aria-labelledby="imports" className="flex flex-col gap-3">
      <header className="flex items-baseline gap-2">
        <h2 id="imports" className="text-sm font-semibold uppercase tracking-wide text-slate-300">
          Imports
        </h2>
        {data && <span className="text-sm tabular-nums text-slate-500">{data.length}</span>}
      </header>
      {isPending && <p className="text-slate-400">Loading</p>}
      {error && <p className="text-red-400">Backend unavailable</p>}
      {data?.length === 0 && (
        <p className="rounded-lg border border-dashed border-slate-800 px-4 py-6 text-center text-slate-400">
          No Imports yet. Choose a card folder to import your first.
        </p>
      )}
      {data && data.length > 0 && (
        <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
          {data.map((imp) => (
            <li key={imp.id} className="first:rounded-t-lg last:rounded-b-lg hover:bg-slate-900">
              <Link
                to="/camera-ingester/$id"
                params={{ id: imp.id }}
                title={imp.directory}
                className="flex min-h-11 min-w-0 flex-col gap-1 px-4 py-3"
              >
                <span className="flex min-w-0 items-center gap-3">
                  <span className="min-w-0 flex-1 truncate font-medium">{imp.name}</span>
                  <span className="shrink-0 text-sm text-slate-400">{imp.cameraName ?? "Unlabelled"}</span>
                  <StatusBadge status={imp.status} />
                </span>
                <ImportStats imp={imp} />
                <time dateTime={imp.createdAt} className="text-sm text-slate-500">
                  {new Date(imp.createdAt).toLocaleString()}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function CameraIngester() {
  return (
    <div className="flex min-w-0 max-w-3xl flex-col gap-6">
      <h1 className="text-2xl font-semibold">Camera Ingester</h1>
      <CardPicker />
      <ImportList />
      <CamerasPanel />
    </div>
  );
}
