import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";

// Initiate M-Pesa payment — auto-refetches RSVPs to update status
export function useInitiatePayment(hangoutId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ rsvpId, phone }: { rsvpId: string; phone: string }) =>
      api.initiatePayment(rsvpId, phone),
    onSuccess: () => {
      // Refetch RSVPs to pick up payment status change
      queryClient.invalidateQueries({ queryKey: ["rsvps", hangoutId] });
    },
  });
}
