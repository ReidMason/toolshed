import { Link, Outlet } from "@tanstack/react-router";
import { Home } from "lucide-react";

import { tools } from "@/lib/tools";

const linkClass = "flex items-center gap-2 rounded px-3 py-2 text-slate-300 hover:bg-slate-800";

export function AppShell() {
  return (
    <div className="flex min-h-screen bg-slate-950 text-slate-100">
      <nav className="flex w-56 shrink-0 flex-col gap-1 border-r border-slate-800 p-3">
        <Link to="/" className={linkClass} activeOptions={{ exact: true }} activeProps={{ className: `${linkClass} bg-slate-800` }}>
          <Home className="size-4" />
          Toolshed
        </Link>
        {tools.map((tool) => (
          <Link key={tool.id} to={tool.route} className={linkClass} activeProps={{ className: `${linkClass} bg-slate-800` }}>
            <tool.icon className="size-4" />
            {tool.name}
          </Link>
        ))}
      </nav>
      <main className="flex-1 p-6">
        <Outlet />
      </main>
    </div>
  );
}
