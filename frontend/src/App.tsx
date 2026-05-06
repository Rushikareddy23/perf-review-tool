import { useEffect } from "react";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

import { Layout } from "@/components/Layout";
import { GoalsPage } from "@/pages/GoalsPage";
import { LoginPage } from "@/pages/LoginPage";
import { ReviewsPage } from "@/pages/ReviewsPage";
import { TeamPage } from "@/pages/TeamPage";
import { useAuth } from "@/hooks/useAuth";

const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 30_000, refetchOnWindowFocus: false } },
});

function ProtectedRoutes() {
  const { accessToken, bootstrap } = useAuth();
  useEffect(() => { bootstrap(); }, [bootstrap]);
  if (!accessToken) return <Navigate to="/login" replace />;
  return <Layout />;
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route element={<ProtectedRoutes />}>
            <Route index element={<GoalsPage />} />
            <Route path="team" element={<TeamPage />} />
            <Route path="reviews" element={<ReviewsPage />} />
            <Route path="reviews/new" element={<ReviewsPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </QueryClientProvider>
  );
}
