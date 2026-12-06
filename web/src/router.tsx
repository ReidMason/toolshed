import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";

import { AppShell } from "@/components/AppShell";
import { tools } from "@/lib/tools";
import { Home } from "@/pages/Home";
import { NotFound } from "@/pages/NotFound";

const rootRoute = createRootRoute({ component: AppShell, notFoundComponent: NotFound });
const homeRoute = createRoute({ getParentRoute: () => rootRoute, path: "/", component: Home });
const toolRoutes = tools.map((tool) =>
  createRoute({ getParentRoute: () => rootRoute, path: tool.route, component: tool.component }),
);

export const router = createRouter({ routeTree: rootRoute.addChildren([homeRoute, ...toolRoutes]) });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
