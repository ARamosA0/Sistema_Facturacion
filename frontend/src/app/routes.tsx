import { Navigate, type RouteObject } from "react-router";
import { SignInPage } from "../features/auth/SignInPage";
import { OrganizationPage } from "../features/organization/OrganizationPage";
import { OrganizationsPage } from "../features/organization/OrganizationsPage";
import { PointsOfSalePage } from "../features/points-of-sale/PointsOfSalePage";
import { SalesPage } from "../features/sales/SalesPage";
import { WorkersPage } from "../features/workers/WorkersPage";
import { HomeRedirect, RequireRole } from "../shared/auth/guards";
import { AppLayout } from "./AppLayout";

export const routes: RouteObject[] = [
  { path: "/", element: <HomeRedirect /> },
  { path: "/sign-in", element: <SignInPage /> },
  {
    element: <RequireRole roles={["admin", "owner", "worker"]} />,
    children: [
      {
        element: <AppLayout />,
        children: [
          {
            element: <RequireRole roles={["admin"]} />,
            children: [{ path: "/organizations", element: <OrganizationsPage /> }],
          },
          {
            element: <RequireRole roles={["owner"]} />,
            children: [
              { path: "/organization", element: <OrganizationPage /> },
              { path: "/points-of-sale", element: <PointsOfSalePage /> },
              { path: "/workers", element: <WorkersPage /> },
            ],
          },
          {
            element: <RequireRole roles={["worker"]} />,
            children: [{ path: "/sales", element: <SalesPage /> }],
          },
        ],
      },
    ],
  },
  { path: "*", element: <Navigate to="/" replace /> },
];
