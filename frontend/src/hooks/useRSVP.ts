import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";

// Fetch RSVPs for a hangout (public)
export function useHangoutRSVPs(hangoutId: string) {
  return useQuery({
    queryKey: ["rsvps", hangoutId],
    queryFn: () => api.getHangoutRSVPs(hangoutId),
    enabled: !!hangoutId,
  });
}

// RSVP to a hangout — auto-refetches the RSVP list
export function useRSVPToHangout(hangoutId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => api.rsvpToHangout(hangoutId),
    onSuccess: () => {
      // Refetch RSVPs so the list updates immediately
      queryClient.invalidateQueries({ queryKey: ["rsvps", hangoutId] });
    },
  });
}

// Cancel an RSVP
export function useCancelRSVP(hangoutId: string) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (rsvpId: string) => api.cancelRSVP(rsvpId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["rsvps", hangoutId] });
    },
  });
}
