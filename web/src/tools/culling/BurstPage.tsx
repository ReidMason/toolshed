import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, Navigate, useNavigate, useParams, useSearch } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { getBurst, markBurstReviewed } from "@/api/sdk.gen";
import { textLinkClass } from "@/lib/classes";
import { BurstNav, useBurstCount, useGoToBurst } from "@/tools/culling/BurstNav";
import { PhotoImage } from "@/tools/culling/PhotoImage";
import { PickButton } from "@/tools/culling/PickButton";
import { photoImageUrl } from "@/tools/culling/lib/photoImageUrl";
import { burstsKey } from "@/tools/culling/lib/queryKeys";
import { useSwipeNav } from "@/tools/culling/lib/useSwipeNav";

function useMarkReviewed(number: number, onSuccess?: () => void) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => markBurstReviewed({ path: { number }, throwOnError: true }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: burstsKey });
      onSuccess?.();
    },
  });
}

const outlineButtonClass =
  "inline-flex min-h-11 items-center justify-center rounded-md border border-slate-600 px-4 font-medium text-slate-200 hover:bg-slate-800 disabled:opacity-60";
const dialogButtonClass = `${outlineButtonClass} flex-1`;

function FailedAlert() {
  return (
    <span role="alert" className="text-sm text-red-400">
      Failed
    </span>
  );
}

function MarkReviewedPrompt({ number, onDone, onCancel }: { number: number; onDone: () => void; onCancel: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);
  const mark = useMarkReviewed(number, onDone);
  useEffect(() => {
    dialog.current?.showModal();
  }, []);
  return (
    <dialog
      ref={dialog}
      aria-labelledby="mark-reviewed-prompt"
      onClose={onCancel}
      className="m-auto w-[calc(100%-1rem)] max-w-sm rounded-xl border border-slate-700 bg-slate-900 p-5 text-slate-100 backdrop:bg-slate-950/70"
    >
      <h2 id="mark-reviewed-prompt" className="text-lg font-semibold">
        No pictures selected. Mark as reviewed?
      </h2>
      {mark.error && (
        <p className="mt-2">
          <FailedAlert />
        </p>
      )}
      <div className="mt-4 flex gap-2">
        <button type="button" disabled={mark.isPending} onClick={() => mark.mutate()} className={dialogButtonClass}>
          Mark reviewed
        </button>
        <button type="button" disabled={mark.isPending} onClick={onDone} className={dialogButtonClass}>
          Skip
        </button>
      </div>
    </dialog>
  );
}

function MarkReviewedButton({ number }: { number: number }) {
  const mark = useMarkReviewed(number);
  return (
    <div className="flex items-center gap-2">
      <button
        type="button"
        disabled={mark.isPending}
        onClick={() => mark.mutate()}
        className={outlineButtonClass}
      >
        Mark reviewed
      </button>
      {mark.error && <FailedAlert />}
    </div>
  );
}

export function BurstPage() {
  const { number } = useParams({ from: "/culling/review/$number" });
  const { photo: openPath } = useSearch({ from: "/culling/review/$number" });
  const { data, error, isPending } = useQuery({
    queryKey: [...burstsKey, number],
    queryFn: async () => {
      const { data, response } = await getBurst({ path: { number: Number(number) } });
      if (response?.status === 404) return null;
      if (!data) throw new Error("Backend unavailable");
      return data;
    },
  });

  const total = useBurstCount();
  const navigate = useNavigate();
  const goToBurst = useGoToBurst();
  const burstNumber = Number(number);
  const openIndex = data ? data.photos.findIndex((photo) => photo.path === openPath) : -1;
  const goToPhoto = (index: number) => {
    const photo = data?.photos[index];
    if (photo) void navigate({ to: "/culling/review/$number", params: { number }, search: { photo: photo.path } });
  };
  const [promptTarget, setPromptTarget] = useState<number | null>(null);
  const goToNeighbourBurst = (target: number) => {
    if (target >= 1 && (total === undefined || target <= total)) void goToBurst(target);
  };
  const goToNextBurst = () => {
    const target = burstNumber + 1;
    if (data && !data.reviewed) setPromptTarget(target);
    else if (total === undefined || target <= total) goToNeighbourBurst(target);
  };
  const swipe = useSwipeNav(
    openIndex >= 0
      ? { onPrevious: () => goToPhoto(openIndex - 1), onNext: () => goToPhoto(openIndex + 1) }
      : { onPrevious: () => goToNeighbourBurst(burstNumber - 1), onNext: goToNextBurst },
  );

  if (!/^[1-9]\d*$/.test(number) || data === null) return <Navigate to="/culling" replace />;
  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;

  if (openIndex >= 0) {
    const open = data.photos[openIndex];
    const previous = data.photos[openIndex - 1];
    const next = data.photos[openIndex + 1];
    return (
      <div {...swipe} className="flex min-w-0 max-w-5xl touch-pan-y flex-col gap-4">
        <Link to="/culling/review/$number" params={{ number }} search={{}} className={textLinkClass}>
          Back to Burst {number}
        </Link>
        <h1 title={open.path} className="min-w-0 truncate text-xl font-semibold">
          {open.path}
        </h1>
        <PhotoImage kind="preview" path={open.path} className="h-auto max-h-[80vh] w-full" />
        <div className="flex min-w-0 flex-wrap items-center gap-x-4">
          {previous && (
            <Link to="/culling/review/$number" params={{ number }} search={{ photo: previous.path }} className={textLinkClass}>
              Previous
            </Link>
          )}
          {next && (
            <Link to="/culling/review/$number" params={{ number }} search={{ photo: next.path }} className={textLinkClass}>
              Next
            </Link>
          )}
          <a href={photoImageUrl("preview", open.path)} target="_blank" rel="noreferrer" className={textLinkClass}>
            Open full size
          </a>
          <PickButton path={open.path} picked={open.picked} />
        </div>
      </div>
    );
  }

  return (
    <div {...swipe} className="flex min-w-0 touch-pan-y flex-col gap-4">
      <Link to="/culling" className={textLinkClass}>
        Back to Bursts
      </Link>
      <BurstNav
        number={burstNumber}
        total={total}
        nextDisabled={total !== undefined && burstNumber >= total && data.reviewed}
        onPrevious={() => goToNeighbourBurst(burstNumber - 1)}
        onNext={goToNextBurst}
      />
      <h1 className="text-2xl font-semibold">Burst {data.number}</h1>
      <p className="text-sm text-slate-400">
        {data.photoCount} {data.photoCount === 1 ? "Photo" : "Photos"} · {data.reviewed ? "Reviewed" : "Unreviewed"}
      </p>
      <MarkReviewedButton number={data.number} />
      {promptTarget !== null && (
        <MarkReviewedPrompt
          number={data.number}
          onDone={() => {
            setPromptTarget(null);
            if (total !== undefined && promptTarget > total) void navigate({ to: "/culling" });
            else goToNeighbourBurst(promptTarget);
          }}
          onCancel={() => setPromptTarget(null)}
        />
      )}
      <ul className="grid grid-cols-2 gap-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
        {data.photos.map((photo) => (
          <li key={photo.path} className="relative min-w-0 overflow-hidden rounded-lg border border-slate-800">
            <Link
              to="/culling/review/$number"
              params={{ number }}
              search={{ photo: photo.path }}
              aria-label={`Open ${photo.path}`}
              className="flex min-h-11 min-w-0 flex-col hover:bg-slate-900"
            >
              <PhotoImage kind="thumbnail" path={photo.path} className="aspect-[3/2] w-full" />
            </Link>
            <div className="absolute right-1 top-1">
              <PickButton compact path={photo.path} picked={photo.picked} />
            </div>
          </li>
        ))}
      </ul>
    </div>
  );
}
