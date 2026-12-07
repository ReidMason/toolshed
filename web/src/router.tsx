import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";

import { AppShell } from "@/components/AppShell";
import { tools } from "@/lib/tools";
import { Home } from "@/pages/Home";
import { NotFound } from "@/pages/NotFound";
import { BundlePage } from "@/tools/files/BundlePage";
import { NewSnippet } from "@/tools/snippets/NewSnippet";
import { SnippetPage } from "@/tools/snippets/SnippetPage";

const rootRoute = createRootRoute({ component: AppShell, notFoundComponent: NotFound });
const homeRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Home });
const toolRoutes = tools.map((tool) =>
  createRoute({ getParentRoute: () => rootRoute, path: tool.route, component: tool.component }),
);
const bundleRoute = createRoute({ getParentRoute: () => rootRoute, path: "/files/$id", component: BundlePage });
const newSnippetRoute = createRoute({ getParentRoute: () => rootRoute, path: "/snippets/new", component: NewSnippet });
const snippetRoute = createRoute({ getParentRoute: () => rootRoute, path: "/snippets/$id", component: SnippetPage });

export const router = createRouter({ routeTree: rootRoute.addChildren([homeRoute, ...toolRoutes, bundleRoute, newSnippetRoute, snippetRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
