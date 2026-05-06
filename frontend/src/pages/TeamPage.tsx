import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";

import { reports } from "@/api/endpoints";

export function TeamPage() {
  const { data } = useQuery({
    queryKey: ["reports"],
    queryFn: async () => (await reports.list()).data,
  });
  const list = data?.results ?? [];

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">My Team</h1>
      <ul className="bg-white border rounded-lg divide-y">
        {list.map((u) => (
          <li key={u.id} className="p-4 flex items-center justify-between">
            <div>
              <h3 className="font-semibold">{u.full_name}</h3>
              <p className="text-sm text-slate-500">{u.job_title || "—"} · {u.email}</p>
            </div>
            <Link to={`/reviews/new?employee_id=${u.id}`}
              className="text-sm bg-brand-500 hover:bg-brand-600 text-white px-3 py-1.5 rounded">
              Write review
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}
