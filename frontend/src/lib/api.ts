import { ApiResponse, AuthResponse, Event, Hangout, RSVP, User } from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

class ApiClient {
  private token: string | null = null;

  setToken(token: string | null) {
    this.token = token;
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const headers: Record<string, string> = {
      "Content-Type": "application/json",
      ...((options.headers as Record<string, string>) || {}),
    };

    if (this.token) {
      headers["Authorization"] = `Bearer ${this.token}`;
    }

    const res = await fetch(`${API_BASE}${endpoint}`, {
      ...options,
      headers,
    });

    const json: ApiResponse<T> = await res.json();

    if (!json.success) {
      throw new Error(json.error || "Something went wrong");
    }

    return json.data as T;
  }

  // Auth
  async register(phone: string, name: string): Promise<AuthResponse> {
    return this.request<AuthResponse>("/api/auth/register", {
      method: "POST",
      body: JSON.stringify({ phone, name }),
    });
  }

  async login(phone: string): Promise<AuthResponse> {
    return this.request<AuthResponse>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ phone }),
    });
  }

  async getMe(): Promise<User> {
    return this.request<User>("/api/users/me");
  }

  async updateMe(name: string, email: string): Promise<User> {
    return this.request<User>("/api/users/me", {
      method: "PUT",
      body: JSON.stringify({ name, email }),
    });
  }

  // Events (public)
  async getEvents(limit = 20, offset = 0, category?: string): Promise<Event[]> {
    const params = new URLSearchParams({
      limit: limit.toString(),
      offset: offset.toString(),
    });
    if (category) params.set("category", category);
    return this.request<Event[]>(`/api/events?${params}`);
  }

  async getFeaturedEvents(limit = 10): Promise<Event[]> {
    return this.request<Event[]>(`/api/events/featured?limit=${limit}`);
  }

  async getWeekendEvents(): Promise<Event[]> {
    return this.request<Event[]>("/api/events/weekend");
  }

  async getEvent(id: string): Promise<Event> {
    return this.request<Event>(`/api/events/${id}`);
  }

  // Hangouts (protected)
  async createHangoutFromEvent(eventId: string): Promise<Hangout> {
    return this.request<Hangout>("/api/hangouts/from-event", {
      method: "POST",
      body: JSON.stringify({ event_id: eventId }),
    });
  }

  async createHangout(data: {
    title: string;
    description?: string;
    location?: string;
    price_per_person: number;
    hangout_date: string;
    hangout_time?: string;
    max_people?: number;
  }): Promise<Hangout> {
    return this.request<Hangout>("/api/hangouts", {
      method: "POST",
      body: JSON.stringify(data),
    });
  }

  async getMyHangouts(limit = 20, offset = 0): Promise<Hangout[]> {
    return this.request<Hangout[]>(
      `/api/hangouts/mine?limit=${limit}&offset=${offset}`
    );
  }

  async getHangoutByCode(code: string): Promise<Hangout> {
    return this.request<Hangout>(`/api/hangouts/join/${code}`);
  }

  async getHangout(id: string): Promise<Hangout> {
    return this.request<Hangout>(`/api/hangouts/${id}`);
  }

  // RSVPs (protected)
  async rsvpToHangout(hangoutId: string): Promise<RSVP> {
    return this.request<RSVP>(`/api/hangouts/${hangoutId}/rsvp`, {
      method: "POST",
    });
  }

  async getHangoutRSVPs(hangoutId: string): Promise<RSVP[]> {
    return this.request<RSVP[]>(`/api/hangouts/${hangoutId}/rsvps`);
  }

  async cancelRSVP(rsvpId: string): Promise<void> {
    return this.request<void>(`/api/rsvps/${rsvpId}`, {
      method: "DELETE",
    });
  }

  // Payments (protected)
  async initiatePayment(rsvpId: string, phone: string) {
    return this.request("/api/payments/initiate", {
      method: "POST",
      body: JSON.stringify({ rsvp_id: rsvpId, phone }),
    });
  }

  async getPaymentStatus(paymentId: string) {
    return this.request(`/api/payments/${paymentId}/status`);
  }
}

// Singleton
export const api = new ApiClient();
