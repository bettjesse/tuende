package main

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/config"
	"github.com/jessebett/tuende/internal/database"
	"github.com/jessebett/tuende/internal/model"
)

func main() {
	log.Println("🌱 Seeding database with sample data...")

	// Load config and connect to database
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations first
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create sample user
	user := model.User{
		ID:    uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Phone: "254712345678",
		Name:  "Demo User",
		Email: "demo@tuende.app",
	}
	db.FirstOrCreate(&user, model.User{ID: user.ID})
	log.Printf("✅ Created user: %s", user.Name)

	// Sample events
	events := []model.Event{
		{
			Title:          "Wine Tasting Experience",
			Description:    "Join us for an evening of fine wines from around the world. Sample 6 different wines paired with artisan cheeses.",
			VenueName:      "Grape Wine Bar",
			VenueAddress:   "Westlands, Nairobi",
			Latitude:       -1.2676,
			Longitude:      36.8112,
			Category:       model.CategoryFoodDrink,
			Price:          2000,
			Capacity:       20,
			SpotsRemaining: 18,
			EventDate:      getNextSaturday(),
			EventTime:      "15:00",
			IsFeatured:     true,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Karura Forest Hike",
			Description:    "Early morning hike through the beautiful Karura Forest. We'll explore the waterfall trail and spot some wildlife!",
			VenueName:      "Karura Forest",
			VenueAddress:   "Karura Forest, Limuru Road",
			Latitude:       -1.2374,
			Longitude:      36.8339,
			Category:       model.CategoryOutdoors,
			Price:          500,
			Capacity:       30,
			SpotsRemaining: 25,
			EventDate:      getNextSunday(),
			EventTime:      "07:00",
			IsFeatured:     true,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Rooftop Sunset Party",
			Description:    "Dance the night away with the best DJs in Nairobi. Amazing views, great cocktails, and unforgettable vibes!",
			VenueName:      "Sky Lounge",
			VenueAddress:   "Kempinski Hotel, Nairobi",
			Latitude:       -1.2579,
			Longitude:      36.8030,
			Category:       model.CategoryNightlife,
			Price:          3000,
			Capacity:       100,
			SpotsRemaining: 75,
			EventDate:      getNextSaturday(),
			EventTime:      "18:00",
			IsFeatured:     true,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Pottery Workshop",
			Description:    "Learn the art of pottery making. Create your own ceramic piece to take home. All materials provided.",
			VenueName:      "Clay Studio",
			VenueAddress:   "Karen, Nairobi",
			Latitude:       -1.3200,
			Longitude:      36.7108,
			Category:       model.CategoryArts,
			Price:          2500,
			Capacity:       12,
			SpotsRemaining: 8,
			EventDate:      getNextSunday(),
			EventTime:      "10:00",
			IsFeatured:     false,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "5-a-side Football Tournament",
			Description:    "Bring your squad for the ultimate football showdown. Prizes for winners!",
			VenueName:      "Goals Sports Centre",
			VenueAddress:   "Langata Road, Nairobi",
			Latitude:       -1.3142,
			Longitude:      36.7592,
			Category:       model.CategorySports,
			Price:          1500,
			Capacity:       40,
			SpotsRemaining: 35,
			EventDate:      getNextSaturday(),
			EventTime:      "09:00",
			IsFeatured:     false,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Jazz Brunch",
			Description:    "Enjoy a relaxed Sunday brunch with live jazz music. Unlimited mimosas included!",
			VenueName:      "The Terrace",
			VenueAddress:   "Kilimani, Nairobi",
			Latitude:       -1.2869,
			Longitude:      36.7831,
			Category:       model.CategoryFoodDrink,
			Price:          3500,
			Capacity:       50,
			SpotsRemaining: 42,
			EventDate:      getNextSunday(),
			EventTime:      "11:00",
			IsFeatured:     true,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Nairobi City Walking Tour",
			Description:    "Discover hidden gems of Nairobi with our expert guide. Learn the history and culture of our beautiful city.",
			VenueName:      "Kenyatta International Convention Centre",
			VenueAddress:   "KICC, City Centre",
			Latitude:       -1.2863,
			Longitude:      36.8235,
			Category:       model.CategoryOther,
			Price:          1000,
			Capacity:       15,
			SpotsRemaining: 12,
			EventDate:      getNextSaturday(),
			EventTime:      "09:30",
			IsFeatured:     false,
			OrganizerID:    &user.ID,
		},
		{
			Title:          "Nyama Choma Night",
			Description:    "The best nyama choma in town! Live music, cold drinks, and great company.",
			VenueName:      "Carnivore Restaurant",
			VenueAddress:   "Langata Road, Nairobi",
			Latitude:       -1.3241,
			Longitude:      36.7650,
			Category:       model.CategoryFoodDrink,
			Price:          2500,
			Capacity:       60,
			SpotsRemaining: 45,
			EventDate:      getNextSaturday(),
			EventTime:      "19:00",
			IsFeatured:     true,
			OrganizerID:    &user.ID,
		},
	}

	for _, event := range events {
		result := db.FirstOrCreate(&event, model.Event{Title: event.Title, EventDate: event.EventDate})
		if result.RowsAffected > 0 {
			log.Printf("✅ Created event: %s", event.Title)
		} else {
			log.Printf("⏭️  Event exists: %s", event.Title)
		}
	}

	log.Println("🎉 Database seeding completed!")
}

func getNextSaturday() time.Time {
	now := time.Now()
	daysUntilSaturday := (6 - int(now.Weekday()) + 7) % 7
	if daysUntilSaturday == 0 {
		daysUntilSaturday = 7
	}
	return now.AddDate(0, 0, daysUntilSaturday).Truncate(24 * time.Hour)
}

func getNextSunday() time.Time {
	return getNextSaturday().AddDate(0, 0, 1)
}
