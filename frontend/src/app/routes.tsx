import { Navigate, type RouteObject } from "react-router";
import { SignInPage } from "../features/auth/SignInPage";
import { CashPage } from "../features/cash/CashPage";
import { DeparturesPage } from "../features/departures/DeparturesPage";
import { DriversPage } from "../features/drivers/DriversPage";
import { OrganizationPage } from "../features/organization/OrganizationPage";
import { HistoryPage } from "../features/history/HistoryPage";
import { PlansPage } from "../features/plans/PlansPage";
import { SubscriptionPage } from "../features/subscription/SubscriptionPage";
import { IntegrationsPage } from "../features/integrations/IntegrationsPage";
import { OrganizationsPage } from "../features/organization/OrganizationsPage";
import { PointOfSalePage } from "../features/points-of-sale/PointOfSalePage";
import { PointsOfSalePage } from "../features/points-of-sale/PointsOfSalePage";
import { BusinessDayPage } from "../features/reports/BusinessDayPage";
import { BusinessDaysPage } from "../features/reports/BusinessDaysPage";
import { DailyReportPage } from "../features/reports/DailyReportPage";
import { TodayPage } from "../features/reports/TodayPage";
import { RoutesPage } from "../features/routes/RoutesPage";
import { NewSalePage } from "../features/sales/NewSalePage";
import { WorkerPage } from "../features/workers/WorkerPage";
import { WorkersPage } from "../features/workers/WorkersPage";
import { OrganizationAdminPage } from "../features/admin/OrganizationAdminPage";
import { ReauthenticateGate } from "../features/admin/ReauthenticateGate";
import { HomeRedirect, RequireRole } from "../shared/auth/guards";
import { OrganizationRoute } from "../shared/auth/session";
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
            children: [
              { path: "/organizations", element: <OrganizationsPage /> },
              { path: "/plans", element: <PlansPage /> },
              {
                // The owner's pages, acting on the organization in the route.
                path: "/organizations/:orgId",
                element: <OrganizationRoute />,
                children: [
                  { index: true, element: <OrganizationAdminPage /> },
                  { path: "workers", element: <WorkersPage /> },
                  {
                    path: "reports",
                    element: <ReauthenticateGate />,
                    children: [
                      { path: "days", element: <BusinessDaysPage /> },
                      { path: "days/:dayId", element: <BusinessDayPage /> },
                      { path: "daily", element: <DailyReportPage /> },
                    ],
                  },
                ],
              },
            ],
          },
          {
            element: <RequireRole roles={["owner"]} />,
            children: [
              { path: "/today", element: <TodayPage /> },
              { path: "/organization", element: <OrganizationPage /> },
              { path: "/integrations", element: <IntegrationsPage /> },
              { path: "/history", element: <HistoryPage /> },
              { path: "/subscription", element: <SubscriptionPage /> },
              { path: "/points-of-sale", element: <PointsOfSalePage /> },
              { path: "/points-of-sale/:posId", element: <PointOfSalePage /> },
              { path: "/workers", element: <WorkersPage /> },
              { path: "/workers/:userId", element: <WorkerPage /> },
              { path: "/routes", element: <RoutesPage /> },
              { path: "/departures", element: <DeparturesPage /> },
              { path: "/drivers", element: <DriversPage /> },
              { path: "/reports/days", element: <BusinessDaysPage /> },
              { path: "/reports/days/:dayId", element: <BusinessDayPage /> },
            ],
          },
          {
            element: <RequireRole roles={["worker"]} />,
            children: [
              { path: "/sales", element: <NewSalePage /> },
              { path: "/sales/new", element: <Navigate to="/sales" replace /> }, // the counter used to live here
              { path: "/cash", element: <CashPage /> },
            ],
          },
          {
            element: <RequireRole roles={["owner", "worker"]} />,
            children: [{ path: "/reports/daily", element: <DailyReportPage /> }],
          },
        ],
      },
    ],
  },
  { path: "*", element: <Navigate to="/" replace /> },
];
