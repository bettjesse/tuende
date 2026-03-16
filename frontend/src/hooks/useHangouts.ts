import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";

// Fetch user's hangouts
export function useMyHangouts(limit = 20, offset = 0) {
  return useQuery({
    queryKey: ["hangouts", "mine", limit, offset],
    queryFn: () => api.getMyHangouts(limit, offset),
  });
}

// Fetch a single hangout by ID
export function useHangout(id: string) {
  return useQuery({
    queryKey: ["hangouts", id],
    queryFn: () => api.getHangout(id),
    enabled: !!id,
  });
}

// Fetch a hangout by share code (public — no auth needed)
export function useHangoutByCode(code: string) {
  return useQuery({
    queryKey: ["hangouts", "code", code],
    queryFn: () => api.getHangoutByCode(code),
    enabled: !!code,
  });
}

// Create a hangout from an event
export function useCreateHangoutFromEvent() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (eventId: string) => api.createHangoutFromEvent(eventId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["hangouts"] });
    },
  });
}

// Create a custom hangout
export function useCreateHangout() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (data: {
      title: string;
      description?: string;
      location?: string;
      price_per_person: number;
      hangout_date: string;
      hangout_time?: string;
      max_people?: number;
    }) => api.createHangout(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["hangouts"] });
    },
  });
}
