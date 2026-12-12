import { Link } from "@tanstack/react-router";

import { useOfferedTools } from "@/lib/useOfferedTools";

export function Home() {
  const tools = useOfferedTools();
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Tools</h1>
      <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {tools.map((tool) => (
          <li key={tool.id}>
            <Link
              to={tool.route}
              className="flex h-full flex-col gap-2 rounded-lg border border-slate-800 p-3 hover:border-sky-500"
            >
              <tool.icon className="size-6 text-sky-400" />
              <span className="font-medium">{tool.name}</span>
              <span className="text-sm text-slate-400">{tool.description}</span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
