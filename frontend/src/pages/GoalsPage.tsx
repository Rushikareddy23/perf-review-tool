import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { goals } from "@/api/endpoints";
import type { Goal } from "@/types";

const statusColor: Record<Goal["status"], string> = {
  not_started: "bg-slate-100 text-slate-700",
  in_progress: "bg-blue-100 text-blue-700",
  at_risk:     "bg-amber-100 text-amber-700",
  completed:   "bg-green-100 text-green-700",
};

export function GoalsPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ["goals"],
    queryFn: async () => (await goals.list()).data,
  });

  const update = useMutation({
    mutationFn: ({ id, body }: { id: number; body: { progress: number; status: Goal["status"] } }) =>
      goals.update(id, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["goals"] }),
  });

  const create = useMutation({
    mutationFn: (g: Partial<Goal>) => goals.create(g),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["goals"] }),
  });

  const list = data?.results ?? [];
  const [newGoal, setNewGoal] = useState<Partial<Goal>>({
    type: "kpi", title: "", description: "", target_value: "",
  });

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">My Goals</h1>

      {isLoading && <p>Loading…</p>}

      <ul className="bg-white border rounded-lg divide-y">
        {list.map((g) => (
          <li key={g.id} className="p-4">
            <div className="flex items-center justify-between mb-2">
              <div>
                <span className={`text-xs px-2 py-0.5 rounded ${statusColor[g.status]} mr-2`}>{g.status.replace("_", " ")}</span>
                <span className="text-xs uppercase text-slate-400 mr-2">{g.type}</span>
                <span className="font-semibold">{g.title}</span>
              </div>
              <span className="text-sm text-slate-500">{g.progress}%</span>
            </div>
            <p className="text-sm text-slate-600 mb-2">{g.description}</p>
            <div className="flex items-center gap-3 mt-2">
              <input type="range" min={0} max={100} step={5} value={g.progress}
                onChange={(e) => update.mutate({ id: g.id, body: { progress: Number(e.target.value), status: g.status } })}
                className="flex-1" />
              <select value={g.status}
                onChange={(e) => update.mutate({ id: g.id, body: { progress: g.progress, status: e.target.value as Goal["status"] } })}
                className="border rounded px-2 py-1 text-sm">
                <option value="not_started">Not started</option>
                <option value="in_progress">In progress</option>
                <option value="at_risk">At risk</option>
                <option value="completed">Completed</option>
              </select>
            </div>
          </li>
        ))}
      </ul>

      <details className="bg-white border rounded-lg p-4">
        <summary className="cursor-pointer font-semibold">+ New goal</summary>
        <div className="mt-4 space-y-2">
          <select value={newGoal.type}
            onChange={(e) => setNewGoal({ ...newGoal, type: e.target.value as Goal["type"] })}
            className="border rounded px-2 py-1 mr-2">
            <option value="kpi">KPI</option>
            <option value="project">Project</option>
            <option value="learning">Learning</option>
            <option value="behavioral">Behavioral</option>
          </select>
          <input placeholder="Title" value={newGoal.title}
            onChange={(e) => setNewGoal({ ...newGoal, title: e.target.value })}
            className="border rounded px-2 py-1 w-full" />
          <textarea placeholder="Description" value={newGoal.description}
            onChange={(e) => setNewGoal({ ...newGoal, description: e.target.value })}
            className="border rounded px-2 py-1 w-full" rows={3} />
          {newGoal.type === "kpi" && (
            <input placeholder="Target value (e.g. 10 PRs)" value={newGoal.target_value}
              onChange={(e) => setNewGoal({ ...newGoal, target_value: e.target.value })}
              className="border rounded px-2 py-1 w-full" />
          )}
          <button
            onClick={() => create.mutate(newGoal)}
            disabled={create.isPending}
            className="bg-brand-500 hover:bg-brand-600 text-white px-4 py-1.5 rounded disabled:opacity-50">
            Create goal
          </button>
          {create.isError && (
            <p className="text-sm text-red-600">
              {(create.error as { response?: { data?: { error?: string } } }).response?.data?.error ?? "Failed"}
            </p>
          )}
        </div>
      </details>
    </div>
  );
}
