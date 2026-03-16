// Types matching the Go backend models

export interface User {
  id: string;
  phone: string;
  name: string;
  email?: string;
  avatar_url?: string;
  created_at: string;
  updated_at: string;
}

export type Category =
  | "food_drink"
  | "outdoors"
  | "nightlife"
  | "sports"
  | "arts"
  | "other";

export interface Event {
  id: string;
  title: string;
  description: string;
  venue_name: string;
  venue_address: string;
  latitude?: number;
  longitude?: number;
  category: Category;
  image_url?: string;
  price: number;
  capacity?: number;
  spots_remaining?: number;
  event_date: string;
  event_time: string;
  is_featured: boolean;
  organizer_id?: string;
  created_at: string;
  updated_at: string;
}

export interface Hangout {
  id: string;
  event_id?: string;
  title: string;
  description?: string;
  location?: string;
  price_per_person: number;
  hangout_date: string;
  hangout_time?: string;
  created_by: string;
  share_code: string;
  max_people?: number;
  event?: Event;
  creator?: User;
  rsvps?: RSVP[];
  created_at: string;
  updated_at: string;
}

export type RSVPStatus = "pending" | "paid" | "cancelled";

export interface RSVP {
  id: string;
  hangout_id: string;
  user_id: string;
  status: RSVPStatus;
  payment_id?: string;
  user?: User;
  created_at: string;
  updated_at: string;
}

export interface Payment {
  id: string;
  rsvp_id?: string;
  user_id: string;
  amount: number;
  mpesa_receipt?: string;
  status: "pending" | "completed" | "failed" | "refunded";
  created_at: string;
  completed_at?: string;
}

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}
