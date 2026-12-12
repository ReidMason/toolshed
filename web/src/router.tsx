import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";

import { AppShell } from "@/components/AppShell";
import { tools } from "@/lib/tools";
import { Home } from "@/pages/Home";
import { NotFound } from "@/pages/NotFound";
import { ImportPage } from "@/tools/camera-ingester/ImportPage";
import { manifest as cullingManifest } from "@/tools/culling/manifest";
import { BurstPage } from "@/tools/culling/BurstPage";
import { BundlePage } from "@/tools/files/BundlePage";
import { manifest as snippetsManifest } from "@/tools/snippets/manifest";
import { NewSnippet } from "@/tools/snippets/NewSnippet";
import { SnippetPage } from "@/tools/snippets/SnippetPage";

const rootRoute = createRootRoute({ component: AppShell, notFoundComponent: NotFound });
const homeRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Home });
const toolRoutes = tools.filter((tool) => tool.id !== snippetsManifest.id && tool.id !== cullingManifest.id).map((tool) =>
  createRoute({ getParentRoute: () => rootRoute, path: tool.route, component: tool.component }),
);
const cullingRoute = createRoute({ getParentRoute: () => rootRoute, path: "/culling", component: cullingManifest.component });
const snippetsRoute = createRoute({ getParentRoute: () => rootRoute, path: "/snippets", component: snippetsManifest.component });
const bundleRoute = createRoute({ getParentRoute: () => rootRoute, path: "/files/$id", component: BundlePage });
const importRoute = createRoute({ getParentRoute: () => rootRoute, path: "/camera-ingester/$id", component: ImportPage });
const burstRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/culling/review/$number",
  component: BurstPage,
  validateSearch: (search: Record<string, unknown>): { photo?: string } => (typeof search.photo === "string" ? { photo: search.photo } : {}),
});
const newSnippetRoute = createRoute({ getParentRoute: () => rootRoute, path: "/snippets/new", component: NewSnippet });
const snippetRoute = createRoute({ getParentRoute: () => rootRoute, path: "/snippets/$id", component: SnippetPage });

export const router = createRouter({ routeTree: rootRoute.addChildren([homeRoute, ...toolRoutes, bundleRoute, importRoute, cullingRoute, burstRoute, snippetsRoute, newSnippetRoute, snippetRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
