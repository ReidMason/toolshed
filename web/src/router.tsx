import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";

import { AppShell } from "@/components/AppShell";
import { tools } from "@/lib/tools";
import { Home } from "@/pages/Home";
import { NotFound } from "@/pages/NotFound";
import { BundlePage } from "@/tools/files/BundlePage";
import { NewBundlePage } from "@/tools/files/NewBundlePage";

const rootRoute = createRootRoute({ component: AppShell, notFoundComponent: NotFound });
const homeRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Home });
const toolRoutes = tools.map((tool) =>
  createRoute({ getParentRoute: () => rootRoute, path: tool.route, component: tool.component }),
);
const newBundleRoute = createRoute({ getParentRoute: () => rootRoute, path: "/files/new", component: NewBundlePage });
const bundleRoute = createRoute({ getParentRoute: () => rootRoute, path: "/files/$id", component: BundlePage });

export const router = createRouter({ routeTree: rootRoute.addChildren([homeRoute, ...toolRoutes, newBundleRoute, bundleRoute]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
