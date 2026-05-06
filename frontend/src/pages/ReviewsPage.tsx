import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useSearchParams } from "react-router-dom";

import { reviews } from "@/api/endpoints";
import { useAuth } from "@/hooks/useAuth";
import type { Review } from "@/types";

export function ReviewsPage() {
  const { user } = useAuth();
  const qc = useQueryClient();
  const [params] = useSearchParams();
  const employeeIdParam = params.get("employee_id");

  const targetId = employeeIdParam ? Number(employeeIdParam) : user?.id;

  const { data } = useQuery({
    enabled: !!targetId,
    queryKey: ["reviews", targetId],
    queryFn: async () => (await reviews.for(targetId!)).data,
  });

  const [r, setR] = useState<Partial<Review>>({
    template: "quarterly", overall_rating: 4, strengths: "", improvements: "",
  });

  const create = useMutation({
    mutationFn: () => reviews.create(targetId!, r),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["reviews", targetId] });
      setR({ template: "quarterly", overall_rating: 4, strengths: "", improvements: "" });
    },
  });

  const list = data?.results ?? [];
  const writing = !!employeeIdParam && (user?.role === "manager" || user?.role === "admin");

  return (
    <div className="space-y-8">
      <h1 className="text-2xl font-bold">Reviews</h1>

      {writing && (
        <section className="bg-white border rounded-lg p-5">
          <h2 className="font-semibold mb-3">Write a new review</h2>
          <div className="space-y-3">
            <select value={r.template}
              onChange={(e) => setR({ ...r, template: e.target.value as Review["template"] })}
              className="border rounded px-2 py-1">
              <option value="quarterly">Quarterly</option>
              <option value="annual">Annual</option>
              <option value="probation">Probation</option>
              <option value="promotion">Promotion</option>
            </select>
            <label className="block text-sm">Overall rating: {r.overall_rating}</label>
            <input type="range" min={1} max={5} value={r.overall_rating}
              onChange={(e) => setR({ ...r, overall_rating: Number(e.target.value) })} className="w-full" />
            <textarea placeholder="Strengths" value={r.strengths}
              onChange={(e) => setR({ ...r, strengths: e.target.value })}
              className="border rounded px-2 py-1 w-full" rows={4} />
            <textarea placeholder="Areas for improvement" value={r.improvements}
              onChange={(e) => setR({ ...r, improvements: e.target.value })}
              className="border rounded px-2 py-1 w-full" rows={4} />
            <button
              onClick={() => create.mutate()}
              disabled={create.isPending}
              className="bg-brand-500 hover:bg-brand-600 text-white px-4 py-1.5 rounded disabled:opacity-50">
              Submit review
            </button>
            {create.isError && (
              <p className="text-sm text-red-600">
                {(create.error as { response?: { data?: { error?: string } } }).response?.data?.error ?? "Failed"}
              </p>
            )}
          </div>
        </section>
      )}

      <section>
        <h2 className="font-semibold mb-3">Past reviews</h2>
        <ul className="bg-white border rounded-lg divide-y">
          {list.length === 0 && <li className="p-4 text-slate-500">No reviews yet.</li>}
          {list.map((rv) => (
            <li key={rv.id} className="p-4">
              <div className="flex justify-between mb-1">
                <span className="text-sm uppercase text-slate-400">{rv.template}</span>
                <span className="text-sm">{"★".repeat(rv.overall_rating)}</span>
              </div>
              <p className="text-sm"><strong>Strengths:</strong> {rv.strengths}</p>
              <p className="text-sm mt-1"><strong>Improvements:</strong> {rv.improvements}</p>
              <p className="text-xs text-slate-400 mt-2">By {rv.reviewer_name} · {new Date(rv.created_at).toLocaleDateString()}</p>
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
