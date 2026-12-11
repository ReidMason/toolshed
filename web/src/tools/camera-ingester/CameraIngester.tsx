import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { FolderUp } from "lucide-react";
import { useRef, useState } from "react";

import { listImports } from "@/api/sdk.gen";
import { ImportStats, ImportSummary, StatusBadge } from "@/tools/camera-ingester/ImportSummary";
import { type CardFile, type DropEntry, collectDropped, pickedCardFiles } from "@/tools/camera-ingester/lib/cardFiles";
import { importsKey } from "@/tools/camera-ingester/lib/queryKeys";
import { type FileProgress, filePercent, overallPercent } from "@/tools/camera-ingester/lib/progress";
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
          {finished} of {files.length} files · {overallPercent(files)}%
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

function CardPicker() {
  const interrupted = useImports().data?.find((imp) => imp.status === "importing");
  const queryClient = useQueryClient();
  const input = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const [importAnyway, setImportAnyway] = useState(false);
  const [progress, setProgress] = useState<Upload | null>(null);

  const run = useMutation({
    mutationFn: async (files: CardFile[]) => {
      const sizes = files.map(({ file }) => ({ size: file.size, loaded: 0 }));
      const paths = files.map(({ path }) => path);
      setProgress({ paths, files: sizes, current: 0 });
      return uploadCard(
        files,
        (index, loaded) => {
          sizes[index] = { ...sizes[index], loaded };
          setProgress({ paths, files: [...sizes], current: index });
        },
        { importAnyway },
      );
    },
    onSettled: async () => {
      setProgress(null);
      await queryClient.invalidateQueries({ queryKey: importsKey });
    },
  });

  const start = (files: CardFile[]) => {
    if (files.length > 0) run.mutate(files);
  };

  const onDrop = async (items: DataTransferItemList) => {
    const entries = [...items].flatMap((item) => item.webkitGetAsEntry() ?? []) as unknown as DropEntry[];
    start(await collectDropped(entries));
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
        Import anyway (re-import files already stored)
      </label>
      <input
        ref={input}
        type="file"
        webkitdirectory=""
        hidden
        onChange={(event) => {
          if (event.target.files) start(pickedCardFiles(event.target.files));
          event.target.value = "";
        }}
      />
      {interrupted && !run.isPending && (
        <p role="status" className="text-amber-300">
          An Import is incomplete
          {interrupted.failedCount > 0 ? ` with ${interrupted.failedCount} failed files` : ""}. Choose the same card
          folder again to resume it; verified files are skipped and failed files are retried.
        </p>
      )}
      {progress && <UploadProgress upload={progress} />}
      {run.error instanceof ImportRefusedError && <p className="text-red-400">{run.error.message}</p>}
      {run.data && run.data.failed.length > 0 && (
        <p className="text-red-400">
          {run.data.failed.length} files failed verification, so the Import is incomplete. Choose the card folder again to retry them. Do not format the card.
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
    </div>
  );
}
