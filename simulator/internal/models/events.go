// FILE: simulator/internal/models/events.go
package models

import "time"

func NowMillis() int64 {
	return time.Now().UnixMilli()
}

type RideRequestEvent struct {
	EventID         string  `json:"event_id"`
	EventType       string  `json:"event_type"`
	Timestamp       int64   `json:"timestamp"`
	RiderID         string  `json:"rider_id"`
	PickupLat       float64 `json:"pickup_lat"`
	PickupLng       float64 `json:"pickup_lng"`
	DropoffLat      float64 `json:"dropoff_lat"`
	DropoffLng      float64 `json:"dropoff_lng"`
	H3CellID        string  `json:"h3_cell_id"`
	RideType        string  `json:"ride_type"`
	EstDistance      float64 `json:"est_distance_km"`
	PickupZoneType  string  `json:"pickup_zone_type"`
	DropoffZoneType string  `json:"dropoff_zone_type"`
	IsAirportRide   bool    `json:"is_airport_ride"`
}

type RiderContextEvent struct {
	EventID            string  `json:"event_id"`
	EventType          string  `json:"event_type"`
	Timestamp          int64   `json:"timestamp"`
	RiderID            string  `json:"rider_id"`
	RequestID          string  `json:"request_id"`
	H3CellID           string  `json:"h3_cell_id"`
	BatteryPct         int     `json:"battery_pct"`
	IsCharging         bool    `json:"is_charging"`
	DeviceOS           string  `json:"device_os"`
	DeviceModel        string  `json:"device_model"`
	AppVersion         string  `json:"app_version"`
	NetworkType        string  `json:"network_type"`
	ScreenBrightness   int     `json:"screen_brightness"`
	SessionDurationSec int     `json:"session_duration_sec"`
	PriceChecks        int     `json:"price_checks"`
	SurgeViewCount     int     `json:"surge_view_count"`
	PreviousDeclines   int     `json:"previous_declines"`
	LifetimeRides      int     `json:"lifetime_rides"`
	AvgMonthlyRides    float64 `json:"avg_monthly_rides"`
	AvgAcceptedSurge   float64 `json:"avg_accepted_surge"`
	MaxAcceptedSurge   float64 `json:"max_accepted_surge"`
	LastRideHoursAgo   float64 `json:"last_ride_hours_ago"`
	CancellationRate   float64 `json:"cancellation_rate"`
	RiderTier          string  `json:"rider_tier"`
	IsReturnTrip       bool    `json:"is_return_trip"`
	IsRecurringRoute   bool    `json:"is_recurring_route"`
	BookingLeadTime    int     `json:"booking_lead_time"`
	TimeToDestUrgency  string  `json:"time_urgency"`
}

type RiderSessionEvent struct {
	EventID     string `json:"event_id"`
	EventType   string `json:"event_type"`
	Timestamp   int64  `json:"timestamp"`
	RiderID     string `json:"rider_id"`
	SessionID   string `json:"session_id"`
	H3CellID    string `json:"h3_cell_id"`
	Action      string `json:"action"`
	BatteryPct  int    `json:"battery_pct"`
	ScreenState string `json:"screen_state"`
}

type DriverLocationEvent struct {
	EventID       string  `json:"event_id"`
	EventType     string  `json:"event_type"`
	Timestamp     int64   `json:"timestamp"`
	DriverID      string  `json:"driver_id"`
	Lat           float64 `json:"lat"`
	Lng           float64 `json:"lng"`
	H3CellID      string  `json:"h3_cell_id"`
	Speed         float64 `json:"speed_kmh"`
	Heading       float64 `json:"heading"`
	Status        string  `json:"status"`
	VehicleType   string  `json:"vehicle_type"`
	FuelPct       int     `json:"fuel_pct"`
	DriverRating  float64 `json:"driver_rating"`
	AcceptRate    float64 `json:"accept_rate"`
	TripCountDay  int     `json:"trip_count_today"`
}

type DriverStatusEvent struct {
	EventID    string  `json:"event_id"`
	EventType  string  `json:"event_type"`
	Timestamp  int64   `json:"timestamp"`
	DriverID   string  `json:"driver_id"`
	PrevStatus string  `json:"prev_status"`
	NewStatus  string  `json:"new_status"`
	H3CellID   string  `json:"h3_cell_id"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
}

type WeatherEvent struct {
	EventID      string  `json:"event_id"`
	EventType    string  `json:"event_type"`
	Timestamp    int64   `json:"timestamp"`
	H3CellID     string  `json:"h3_cell_id"`
	Lat          float64 `json:"lat"`
	Lng          float64 `json:"lng"`
	Temperature  float64 `json:"temperature_c"`
	FeelsLike    float64 `json:"feels_like_c"`
	Humidity     int     `json:"humidity_pct"`
	WindSpeedKmh float64 `json:"wind_speed_kmh"`
	WindGustKmh  float64 `json:"wind_gust_kmh"`
	VisibilityKm float64 `json:"visibility_km"`
	Condition    string  `json:"condition"`
	RainMmH      float64 `json:"rain_mm_per_hour"`
	SnowMmH      float64 `json:"snow_mm_per_hour"`
	Severity     float64 `json:"severity"`
	DrivingRisk  string  `json:"driving_risk"`
}

type WeatherAlertEvent struct {
	EventID       string   `json:"event_id"`
	EventType     string   `json:"event_type"`
	Timestamp     int64    `json:"timestamp"`
	AlertType     string   `json:"alert_type"`
	Severity      string   `json:"severity"`
	AffectedCells []string `json:"affected_cells"`
	StartsAt      int64    `json:"starts_at"`
	EndsAt        int64    `json:"ends_at"`
	Message       string   `json:"message"`
}

type CityEventUpdate struct {
	EventID            string   `json:"event_id"`
	EventType          string   `json:"event_type"`
	Timestamp          int64    `json:"timestamp"`
	CityEventID        string   `json:"city_event_id"`
	Name               string   `json:"name"`
	Category           string   `json:"category"`
	Venue              string   `json:"venue"`
	VenueLat           float64  `json:"venue_lat"`
	VenueLng           float64  `json:"venue_lng"`
	H3CellID           string   `json:"h3_cell_id"`
	StartTime          int64    `json:"start_time"`
	EndTime            int64    `json:"end_time"`
	Phase              string   `json:"phase"`
	ExpectedAttendance int      `json:"expected_attendance"`
	AffectedRadiusKm   float64  `json:"affected_radius_km"`
	AffectedCells      []string `json:"affected_cells"`
	DemandMultiplier   float64  `json:"demand_multiplier"`
	ParkingAvailable   bool     `json:"parking_available"`
	TransitAccessible  bool     `json:"transit_accessible"`
}

type RideCompletionEvent struct {
	EventID      string  `json:"event_id"`
	EventType    string  `json:"event_type"`
	Timestamp    int64   `json:"timestamp"`
	RideID       string  `json:"ride_id"`
	DriverID     string  `json:"driver_id"`
	RiderID      string  `json:"rider_id"`
	PickupLat    float64 `json:"pickup_lat"`
	PickupLng    float64 `json:"pickup_lng"`
	DropoffLat   float64 `json:"dropoff_lat"`
	DropoffLng   float64 `json:"dropoff_lng"`
	H3CellID     string  `json:"h3_cell_id"`
	Duration     int64   `json:"duration_seconds"`
	Distance     float64 `json:"distance_km"`
	BaseFare     float64 `json:"base_fare"`
	SurgeApplied float64 `json:"surge_applied"`
	TotalFare    float64 `json:"total_fare"`
}
