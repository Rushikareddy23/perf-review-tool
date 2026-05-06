import { api } from "./client";
import type { Goal, Review, User } from "@/types";

export const auth = {
  login: (email: string, password: string) =>
    api.post<{ access: string; user: User }>("/auth/login", { email, password }),
  me: () => api.get<User>("/me"),
};

export const goals = {
  list: () => api.get<{ results: Goal[] }>("/goals"),
  create: (g: Partial<Goal>) => api.post<Goal>("/goals", g),
  update: (id: number, body: { progress: number; status: Goal["status"] }) =>
    api.patch<Goal>(`/goals/${id}`, body),
};

export const reports = {
  list: () => api.get<{ results: User[] }>("/reports"),
};

export const reviews = {
  for: (userId: number) => api.get<{ results: Review[] }>(`/users/${userId}/reviews`),
  create: (userId: number, r: Partial<Review>) => api.post<Review>(`/users/${userId}/reviews`, r),
};
