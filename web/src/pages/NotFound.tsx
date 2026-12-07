import { Link } from "@tanstack/react-router";

export function NotFound() {
  return (
    <div className="flex flex-col gap-2">
      <h1 className="text-2xl font-semibold">Page not found</h1>
      <Link to="/" className="inline-flex min-h-11 items-center self-start text-sky-400 hover:underline">
        Back to home
      </Link>
    </div>
  );
}
