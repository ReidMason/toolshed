import { useQuery } from "@tanstack/react-query";
import { Link, Outlet, useRouterState } from "@tanstack/react-router";
import { Home, Menu, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { getHealth } from "@/api/sdk.gen";
import { useOfferedTools } from "@/lib/useOfferedTools";

const linkClass = "flex min-h-11 items-center gap-2 rounded px-3 py-2 text-slate-300 hover:bg-slate-800 md:min-h-0";
const activeClass = `${linkClass} bg-slate-800`;
const iconButtonClass = "flex size-11 shrink-0 items-center justify-center rounded text-slate-300 hover:bg-slate-800";

function NavLinks({ onNavigate }: { onNavigate?: () => void }) {
  const tools = useOfferedTools();
  return (
    <>
      <Link to="/" className={linkClass} activeOptions={{ exact: true }} activeProps={{ className: activeClass }} onClick={onNavigate}>
        <Home className="size-4" />
        Toolshed
      </Link>
      {tools.map((tool) => (
        <Link key={tool.id} to={tool.route} className={linkClass} activeProps={{ className: activeClass }} onClick={onNavigate}>
          <tool.icon className="size-4" />
          {tool.name}
        </Link>
      ))}
    </>
  );
}

function Version() {
  const { data } = useQuery({
    queryKey: ["health"],
    queryFn: async () => {
      const { data } = await getHealth({ throwOnError: true });
      return data;
    },
    staleTime: Infinity,
  });
  if (!data) return null;
  return <p className="mt-auto px-3 py-1 text-xs text-slate-500">{data.version}</p>;
}

function useCurrentTitle() {
  const tools = useOfferedTools();
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const tool = tools.find((t) => pathname === t.route || pathname.startsWith(`${t.route}/`));
  return tool?.name ?? "Toolshed";
}

export function AppShell() {
  const [drawerOpen, setDrawerOpen] = useState(false);
  const title = useCurrentTitle();
  const hamburger = useRef<HTMLButtonElement>(null);
  const wasOpen = useRef(false);
  const closeDrawer = () => setDrawerOpen(false);

  useEffect(() => {
    if (!drawerOpen) {
      if (wasOpen.current) hamburger.current?.focus();
      wasOpen.current = false;
      return;
    }
    wasOpen.current = true;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setDrawerOpen(false);
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [drawerOpen]);

  return (
    <div className="flex min-h-dvh flex-col bg-slate-950 text-slate-100 md:flex-row">
      <header inert={drawerOpen} className="flex items-center gap-2 border-b border-slate-800 p-1 md:hidden">
        <button ref={hamburger} type="button" aria-label="Open menu" aria-expanded={drawerOpen} className={iconButtonClass} onClick={() => setDrawerOpen(true)}>
          <Menu className="size-5" />
        </button>
        <span className="min-w-0 flex-1 truncate font-medium">{title}</span>
        <Link to="/" aria-label="Home" className={iconButtonClass}>
          <Home className="size-5" />
        </Link>
      </header>
      {drawerOpen && (
        <div role="dialog" aria-modal="true" aria-label="Main menu" className="fixed inset-0 z-50 flex md:hidden">
          <nav aria-label="Main" className="flex w-64 max-w-[80vw] flex-col gap-1 border-r border-slate-800 bg-slate-950 p-3">
            <button type="button" aria-label="Close menu" autoFocus className={`${iconButtonClass} self-end`} onClick={closeDrawer}>
              <X className="size-5" />
            </button>
            <NavLinks onNavigate={closeDrawer} />
            <Version />
          </nav>
          <div aria-hidden className="flex-1 bg-black/60" onClick={closeDrawer} />
        </div>
      )}
      <nav aria-label="Main" inert={drawerOpen} className="hidden w-56 shrink-0 flex-col gap-1 border-r border-slate-800 p-3 md:flex">
        <NavLinks />
        <Version />
      </nav>
      <main inert={drawerOpen} className="min-w-0 flex-1 p-4 md:p-6">
        <Outlet />
      </main>
    </div>
  );
}
