import { Navigate, type RouteObject } from "react-router";
import { SignInPage } from "../features/auth/SignInPage";

export const routes: RouteObject[] = [
  { path: "/", element: <Navigate to="/sign-in" replace /> },
  { path: "/sign-in", element: <SignInPage /> },
];
