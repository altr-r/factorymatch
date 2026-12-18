import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createRFQInvitations,
  getBuyerRFQInvitations,
  getRFQMatches,
} from "../../services/api.js";
import {
  getShortlistRecipients,
  shortlistRecipientsKey,
} from "../shortlist/useShortlist.js";

export default function RFQInvitationPanel({ rfqId, buyerId }) {
  const queryClient = useQueryClient();
  const [districtInput, setDistrictInput] = useState("");
  const [district, setDistrict] = useState("");
  const [selectedIds, setSelectedIds] = useState([]);
  const [selectedShortlist, setSelectedShortlist] = useState([]);
  const [mutationError, setMutationError] = useState("");
  const shortlistQuery = useQuery({
    queryKey: shortlistRecipientsKey(buyerId),
    queryFn: ({ signal }) => getShortlistRecipients(signal),
  });
  const matchesQuery = useQuery({
    queryKey: ["rfq-matches", buyerId, rfqId, district],
    queryFn: () => getRFQMatches(rfqId, district),
    refetchInterval: 30_000,
  });
  const invitationsQuery = useQuery({
    queryKey: ["buyer-rfq-invitations", buyerId, rfqId],
    queryFn: () => getBuyerRFQInvitations(rfqId),
  });
  const invitedIds = useMemo(
    () =>
      new Set(
        (invitationsQuery.data || []).map(
          (invitation) => invitation.workshop_id,
        ),
      ),
    [invitationsQuery.data],
  );

  const invitationMutation = useMutation({
    mutationFn: () =>
      createRFQInvitations(rfqId, selectedIds, district, selectedShortlist),
    onSuccess: async () => {
      setSelectedIds([]);
      setSelectedShortlist([]);
      setMutationError("");
      await queryClient.invalidateQueries({
        queryKey: ["buyer-rfq-invitations", buyerId, rfqId],
      });
      await queryClient.invalidateQueries({
        queryKey: ["rfq-matches", buyerId, rfqId],
      });
      await queryClient.invalidateQueries({
        queryKey: shortlistRecipientsKey(buyerId),
      });
      await queryClient.invalidateQueries({
        queryKey: ["buyer-rfq-clarifications", buyerId, rfqId],
      });
    },
    onError: async (error) => {
      setMutationError(error.message);
      await queryClient.invalidateQueries({
        queryKey: ["buyer-rfq-invitations", buyerId, rfqId],
      });
      await queryClient.invalidateQueries({
        queryKey: ["rfq-matches", buyerId, rfqId],
      });
      await queryClient.invalidateQueries({
        queryKey: shortlistRecipientsKey(buyerId),
      });
      await queryClient.invalidateQueries({
        queryKey: ["buyer-rfq-clarifications", buyerId, rfqId],
      });
      const freshInvitations =
        queryClient.getQueryData(["buyer-rfq-invitations", buyerId, rfqId]) ||
        [];
      const freshInvitedIds = new Set(
        freshInvitations.map((invitation) => invitation.workshop_id),
      );
      setSelectedIds((current) =>
        current.filter((id) => !freshInvitedIds.has(id)),
      );
      const saved =
        queryClient.getQueryData(shortlistRecipientsKey(buyerId)) || [];
      setSelectedShortlist((current) =>
        current.filter(
          (id) =>
            !freshInvitedIds.has(id) &&
            saved.some((item) => item.workshop_id === id),
        ),
      );
    },
  });

  const canInvite = matchesQuery.data?.can_invite && invitationsQuery.isSuccess;
  const selectedCount = selectedIds.length + selectedShortlist.length;
  function toggleWorkshop(workshopId, update) {
    update((current) =>
      current.includes(workshopId)
        ? current.filter((id) => id !== workshopId)
        : [...current, workshopId],
    );
  }

  return (
    <section
      aria-labelledby="rfq-matches-title"
      className="mt-8 rounded-2xl border border-line bg-white p-6 sm:p-8"
    >
      <div>
        <p className="text-sm font-semibold text-brand-dark">
          Workshop invitations · RFQ #{rfqId}
        </p>
        <h2
          id="rfq-matches-title"
          className="mt-2 text-2xl font-semibold text-navy"
        >
          Matching workshops and invitations
        </h2>
        <p className="mt-2 text-sm text-muted">
          Matches use the RFQ’s process and material and only include approved
          workshops. Add a location filter to narrow the results.
        </p>
      </div>

      <fieldset className="mt-5 space-y-3 rounded-xl border border-line p-4">
        <legend className="px-1 font-semibold text-navy">
          Invite from your shortlist
        </legend>
        {shortlistQuery.isPending && <p role="status">Loading shortlist…</p>}
        {shortlistQuery.isError && (
          <p role="alert" className="text-sm text-red-800">
            {shortlistQuery.error.message}
          </p>
        )}
        {shortlistQuery.data?.length === 0 && (
          <p className="text-sm text-muted">Your shortlist is empty.</p>
        )}
        {shortlistQuery.data?.map((workshop) => (
          <label
            key={workshop.workshop_id}
            className="flex items-center gap-2 text-sm"
          >
            <input
              type="checkbox"
              className="h-4 w-4 accent-brand"
              checked={selectedShortlist.includes(workshop.workshop_id)}
              disabled={
                !canInvite ||
                invitedIds.has(workshop.workshop_id) ||
                selectedIds.includes(workshop.workshop_id) ||
                invitationMutation.isPending
              }
              onChange={() =>
                toggleWorkshop(workshop.workshop_id, setSelectedShortlist)
              }
            />
            {workshop.name}
            {invitedIds.has(workshop.workshop_id) && " · Already invited"}
          </label>
        ))}
      </fieldset>

      <form
        className="mt-5 flex flex-wrap items-end gap-3"
        onSubmit={(event) => {
          event.preventDefault();
          setSelectedIds([]);
          setDistrict(districtInput.trim());
        }}
      >
        <label className="min-w-56 flex-1 text-sm font-medium text-ink">
          Workshop district or operating area
          <input
            className="mt-1.5 w-full rounded-lg border border-line px-3 py-2.5"
            value={districtInput}
            onChange={(event) => setDistrictInput(event.target.value)}
            maxLength={100}
            placeholder="Optional location filter"
          />
        </label>
        <button className="btn btn-secondary" type="submit">
          Apply location
        </button>
      </form>

      {matchesQuery.isPending && (
        <p className="mt-5 text-muted" role="status">
          Finding matching workshops…
        </p>
      )}
      {matchesQuery.isError && (
        <p className="mt-5 rounded-lg bg-red-50 p-3 text-red-800" role="alert">
          {matchesQuery.error.message}
        </p>
      )}
      {matchesQuery.data && (
        <>
          <p className="mt-5 text-sm text-muted">
            {matchesQuery.data.workshops.length} approved match
            {matchesQuery.data.workshops.length === 1 ? "" : "es"} for{" "}
            {matchesQuery.data.filters.process} ·{" "}
            {matchesQuery.data.filters.material}
            {matchesQuery.data.filters.district
              ? ` · ${matchesQuery.data.filters.district}`
              : ""}
          </p>
          <div className="mt-4 space-y-3">
            {matchesQuery.data.workshops.map((workshop) => {
              const invited = invitedIds.has(workshop.id);
              const checked = selectedIds.includes(workshop.id);
              return (
                <label
                  key={workshop.id}
                  className={`block rounded-xl border p-4 ${invited ? "border-line bg-cloud" : "border-line bg-white"}`}
                >
                  <span className="flex items-start gap-3">
                    <input
                      className="mt-1 h-4 w-4 accent-brand"
                      type="checkbox"
                      checked={checked}
                      disabled={
                        invited ||
                        !canInvite ||
                        selectedShortlist.includes(workshop.id) ||
                        invitationMutation.isPending
                      }
                      onChange={() =>
                        toggleWorkshop(workshop.id, setSelectedIds)
                      }
                    />
                    <span className="min-w-0 flex-1">
                      <span className="flex flex-wrap items-center justify-between gap-2">
                        <span className="font-semibold text-navy">
                          {workshop.name}
                        </span>
                        {invited && (
                          <span className="rounded-full bg-blue-50 px-2.5 py-1 text-xs font-semibold text-blue-800">
                            Already invited
                          </span>
                        )}
                      </span>
                      <span className="mt-1 block text-sm text-muted">
                        {workshop.address}
                        {workshop.operating_locations
                          ? ` · ${workshop.operating_locations}`
                          : ""}
                      </span>
                      <span className="mt-3 flex flex-wrap gap-2">
                        {workshop.capabilities.map((capability) => (
                          <span
                            key={capability.id}
                            className="rounded-md bg-cloud px-2.5 py-1 text-xs text-ink"
                          >
                            {capability.process} · {capability.material} ·{" "}
                            {capability.machine_type}
                          </span>
                        ))}
                      </span>
                    </span>
                  </span>
                </label>
              );
            })}
            {matchesQuery.data.workshops.length === 0 && (
              <p className="rounded-xl border border-dashed border-line p-5 text-sm text-muted">
                No approved workshops match these requirements.
              </p>
            )}
          </div>

          {!matchesQuery.data.can_invite && (
            <p className="mt-4 rounded-lg bg-amber-50 p-3 text-sm text-amber-900">
              Invitations can be sent only while this RFQ is open and before its
              quotation deadline.
            </p>
          )}
          {mutationError && (
            <p
              className="mt-4 rounded-lg bg-red-50 p-3 text-sm text-red-800"
              role="alert"
            >
              {mutationError}
            </p>
          )}
          <button
            className="btn btn-primary mt-4"
            type="button"
            disabled={
              !canInvite || selectedCount === 0 || invitationMutation.isPending
            }
            onClick={() => invitationMutation.mutate()}
          >
            {invitationMutation.isPending
              ? "Sending invitations…"
              : `Invite selected workshops (${selectedCount})`}
          </button>
          {invitationMutation.isSuccess && (
            <p className="mt-3 text-sm text-success" role="status">
              Invitations sent.
            </p>
          )}
        </>
      )}

      <div className="mt-8 border-t border-line pt-6">
        <h3 className="text-lg font-semibold text-navy">Invitation status</h3>
        {invitationsQuery.isPending && (
          <p className="mt-3 text-sm text-muted" role="status">
            Loading invitation statuses…
          </p>
        )}
        {invitationsQuery.isError && (
          <p className="mt-3 text-sm text-red-800" role="alert">
            {invitationsQuery.error.message} Selection is disabled until
            invitation status loads successfully.
          </p>
        )}
        {invitationsQuery.data?.length === 0 && (
          <p className="mt-3 text-sm text-muted">
            No workshops have been invited to this RFQ.
          </p>
        )}
        {invitationsQuery.data?.length > 0 && (
          <ul className="mt-3 divide-y divide-line">
            {invitationsQuery.data.map((invitation) => (
              <li
                key={invitation.id}
                className="flex flex-wrap items-center justify-between gap-3 py-3"
              >
                <span className="font-medium text-ink">
                  {invitation.workshop_name}
                </span>
                <span
                  className={`rounded-full px-3 py-1 text-sm font-semibold capitalize ${invitation.status === "accepted" ? "bg-emerald-50 text-emerald-800" : invitation.status === "declined" ? "bg-red-50 text-red-800" : "bg-amber-50 text-amber-900"}`}
                >
                  {invitation.status}
                </span>
              </li>
            ))}
          </ul>
        )}
      </div>
    </section>
  );
}
