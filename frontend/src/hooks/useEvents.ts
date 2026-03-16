import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { Category } from "@/lib/types";

// Fetch all upcoming events, optionally filtered by category
export function useEvents(category?: Category | "", limit = 20, offset = 0) {
  return useQuery({
    queryKey: ["events", category, limit, offset],
    queryFn: () => api.getEvents(limit, offset, category || undefined),
  });
}

// Fetch featured events
export function useFeaturedEvents(limit = 4) {
  return useQuery({
    queryKey: ["events", "featured", limit],
    queryFn: () => api.getFeaturedEvents(limit),
  });
}

// Fetch weekend events
export function useWeekendEvents() {
  return useQuery({
    queryKey: ["events", "weekend"],
    queryFn: () => api.getWeekendEvents(),
  });
}

// Fetch a single event by ID
export function useEvent(id: string) {
  return useQuery({
    queryKey: ["events", id],
    queryFn: () => api.getEvent(id),
    enabled: !!id, // Don't fetch if no ID
  });
}
