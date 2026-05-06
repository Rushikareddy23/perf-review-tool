export interface User {
  id: number;
  email: string;
  full_name: string;
  role: "admin" | "manager" | "employee";
  manager_id?: number | null;
  job_title?: string;
}

export interface Goal {
  id: number;
  owner_id: number;
  type: "kpi" | "project" | "learning" | "behavioral";
  title: string;
  description: string;
  target_value: string;
  status: "not_started" | "in_progress" | "at_risk" | "completed";
  due_date?: string | null;
  progress: number;
  created_at: string;
}

export interface Review {
  id: number;
  employee_id: number;
  employee_name: string;
  reviewer_id: number;
  reviewer_name: string;
  template: "quarterly" | "annual" | "probation" | "promotion";
  status: "draft" | "submitted" | "approved";
  overall_rating: number;
  strengths: string;
  improvements: string;
  created_at: string;
}
