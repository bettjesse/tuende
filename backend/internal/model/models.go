package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a Tuende user
type User struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Phone     string         `gorm:"uniqueIndex;not null;size:20" json:"phone"`
	Name      string         `gorm:"size:100" json:"name"`
	Email     string         `gorm:"size:255" json:"email,omitempty"`
	AvatarURL string         `json:"avatar_url,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Hangouts []Hangout `gorm:"foreignKey:CreatedBy" json:"hangouts,omitempty"`
	RSVPs    []RSVP    `gorm:"foreignKey:UserID" json:"rsvps,omitempty"`
}

// Category represents event categories
type Category string

const (
	CategoryFoodDrink Category = "food_drink"
	CategoryOutdoors  Category = "outdoors"
	CategoryNightlife Category = "nightlife"
	CategorySports    Category = "sports"
	CategoryArts      Category = "arts"
	CategoryOther     Category = "other"
)

// Event represents a public/venue event
type Event struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Title          string         `gorm:"not null;size:200" json:"title"`
	Description    string         `json:"description"`
	VenueName      string         `gorm:"size:200" json:"venue_name"`
	VenueAddress   string         `json:"venue_address"`
	Latitude       float64        `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude      float64        `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	Category       Category       `gorm:"size:50" json:"category"`
	ImageURL       string         `json:"image_url,omitempty"`
	Price          float64        `gorm:"type:decimal(10,2);not null" json:"price"`
	Capacity       int            `json:"capacity,omitempty"`
	SpotsRemaining int            `json:"spots_remaining,omitempty"`
	EventDate      time.Time      `gorm:"type:date;not null" json:"event_date"`
	EventTime      string         `gorm:"size:10" json:"event_time"` // HH:MM format
	IsFeatured     bool           `gorm:"default:false" json:"is_featured"`
	OrganizerID    *uuid.UUID     `gorm:"type:uuid" json:"organizer_id,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Organizer *User     `gorm:"foreignKey:OrganizerID" json:"organizer,omitempty"`
	Hangouts  []Hangout `gorm:"foreignKey:EventID" json:"hangouts,omitempty"`
	Reviews   []Review  `gorm:"foreignKey:EventID" json:"reviews,omitempty"`
}

// Hangout represents a private group plan
type Hangout struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EventID        *uuid.UUID     `gorm:"type:uuid" json:"event_id,omitempty"`
	Title          string         `gorm:"not null;size:200" json:"title"`
	Description    string         `json:"description,omitempty"`
	Location       string         `json:"location,omitempty"`
	PricePerPerson float64        `gorm:"type:decimal(10,2)" json:"price_per_person"`
	HangoutDate    time.Time      `gorm:"type:date;not null" json:"hangout_date"`
	HangoutTime    string         `gorm:"size:10" json:"hangout_time,omitempty"` // HH:MM format
	CreatedBy      uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	ShareCode      string         `gorm:"uniqueIndex;not null;size:10" json:"share_code"`
	MaxPeople      int            `json:"max_people,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Event   *Event  `gorm:"foreignKey:EventID" json:"event,omitempty"`
	Creator *User   `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	RSVPs   []RSVP  `gorm:"foreignKey:HangoutID" json:"rsvps,omitempty"`
	Photos  []Photo `gorm:"foreignKey:HangoutID" json:"photos,omitempty"`
}

// RSVPStatus represents the status of an RSVP
type RSVPStatus string

const (
	RSVPStatusPending   RSVPStatus = "pending"
	RSVPStatusPaid      RSVPStatus = "paid"
	RSVPStatusCancelled RSVPStatus = "cancelled"
)

// RSVP represents a user's commitment to a hangout
type RSVP struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	HangoutID uuid.UUID      `gorm:"type:uuid;not null" json:"hangout_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null" json:"user_id"`
	Status    RSVPStatus     `gorm:"size:20;default:'pending'" json:"status"`
	PaymentID *uuid.UUID     `gorm:"type:uuid" json:"payment_id,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Hangout *Hangout `gorm:"foreignKey:HangoutID" json:"hangout,omitempty"`
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Payment *Payment `gorm:"foreignKey:PaymentID;constraint:false" json:"payment,omitempty"`
}

// PaymentStatus represents the status of a payment
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

// Payment represents an M-Pesa payment
type Payment struct {
	ID                uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	RSVPID            *uuid.UUID     `gorm:"type:uuid" json:"rsvp_id,omitempty"`
	UserID            uuid.UUID      `gorm:"type:uuid;not null" json:"user_id"`
	Amount            float64        `gorm:"type:decimal(10,2);not null" json:"amount"`
	MpesaReceipt      string         `gorm:"size:50" json:"mpesa_receipt,omitempty"`
	MpesaPhone        string         `gorm:"size:20" json:"mpesa_phone,omitempty"`
	Status            PaymentStatus  `gorm:"size:20;default:'pending'" json:"status"`
	CheckoutRequestID string         `gorm:"size:100" json:"checkout_request_id,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	CompletedAt       *time.Time     `json:"completed_at,omitempty"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations - constraint:false to avoid circular FK issue
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	RSVP *RSVP `gorm:"foreignKey:RSVPID;constraint:false" json:"rsvp,omitempty"`
}

// Photo represents a photo shared after an event
type Photo struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	HangoutID uuid.UUID      `gorm:"type:uuid;not null" json:"hangout_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null" json:"user_id"`
	ImageURL  string         `gorm:"not null" json:"image_url"`
	Caption   string         `json:"caption,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Hangout *Hangout `gorm:"foreignKey:HangoutID" json:"hangout,omitempty"`
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// Review represents a user's review of an event
type Review struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	EventID   uuid.UUID      `gorm:"type:uuid;not null" json:"event_id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null" json:"user_id"`
	Rating    int            `gorm:"check:rating >= 1 AND rating <= 5" json:"rating"`
	Comment   string         `json:"comment,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Event *Event `gorm:"foreignKey:EventID" json:"event,omitempty"`
	User  *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName overrides for proper table names
func (User) TableName() string    { return "users" }
func (Event) TableName() string   { return "events" }
func (Hangout) TableName() string { return "hangouts" }
func (RSVP) TableName() string    { return "rsvps" }
func (Payment) TableName() string { return "payments" }
func (Photo) TableName() string   { return "photos" }
func (Review) TableName() string  { return "reviews" }
