
import { Link } from "react-router";
import { useQuery } from "@tanstack/react-query";
import { ClipboardCheck, ShieldCheck, Users } from "lucide-react";
import { RequestError, WorkspaceContent } from "../../components/WorkspaceContent.jsx";
import { useAuth } from "../../context/useAuth.js";
import { listAdminUsers, listAdminWorkshops } from "./api.js";




export function AdminDashboardPage() {
  const { user } = useAuth();
  const workshops = useQuery({
    queryKey: ["admin-workshops", user.id, "all"],
    queryFn: ({ signal }) => listAdminWorkshops({ signal }),
  });
  const users = useQuery({
    queryKey: ["admin-users", user.id, "all", "all"],
    queryFn: ({ signal }) => listAdminUsers(new URLSearchParams(), { signal }),
  });
  const pending =
    workshops.data?.filter((workshop) =>
      ["pending", "under-review"].includes(workshop.verification_status),
    ).length || 0;
  const corrections =
    workshops.data?.filter(
      (workshop) => workshop.verification_status === "correction-requested",
    ).length || 0;
  const suspended =
    users.data?.filter((account) => account.status === "suspended").length || 0;

  return (
    <WorkspaceContent
      title="Admin dashboard"
      description="Review workshop registrations and control account access from one register."
    >
      <RequestError error={workshops.error || users.error} />
      <div className="grid gap-4 lg:grid-cols-3">
        <Link
          to="/admin/verification"
          className="linked-card rounded-2xl border border-line bg-white p-6"
        >
          <ClipboardCheck className="text-brand" aria-hidden="true" />
          <p className="mt-5 text-4xl font-semibold tracking-tight text-navy">
            {workshops.isPending ? "—" : pending}
          </p>
          <h2 className="mt-2 font-semibold text-navy">
            Workshops awaiting review
          </h2>
          <p className="mt-1 text-sm text-muted">
            {corrections} correction request{corrections === 1 ? "" : "s"}{" "}
            outstanding.
          </p>
        </Link>
        <Link
          to="/admin/users"
          className="linked-card rounded-2xl border border-line bg-white p-6"
        >
          <Users className="text-brand" aria-hidden="true" />
          <p className="mt-5 text-4xl font-semibold tracking-tight text-navy">
            {users.isPending ? "—" : users.data?.length || 0}
          </p>
          <h2 className="mt-2 font-semibold text-navy">Registered accounts</h2>
          <p className="mt-1 text-sm text-muted">
            {suspended} suspended account{suspended === 1 ? "" : "s"}.
          </p>
        </Link>
        <div className="rounded-2xl bg-navy p-6 text-white">
          <ShieldCheck aria-hidden="true" />
          <h2 className="mt-5 text-xl font-semibold">
            Approval controls discovery
          </h2>
          <p className="mt-2 text-sm leading-6 text-blue-100">
            Only approved workshops are shown as verified and become eligible
            for RFQ invitations.
          </p>
        </div>
      </div>
    </WorkspaceContent>
  );
}

