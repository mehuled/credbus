# RedBus - Bus Booking Platform

A production-ready bus booking platform built with Go backend and vanilla JavaScript frontend, demonstrating clean architecture, concurrency handling, and modern web development practices.

## 📸 Screenshots

### Search Page
![Search Page](screenshots/screenshot-search.png)

### Routes Page
![Routes Page](screenshots/screenshot-routes.png)

### Bookings Page
![Bookings Page](screenshots/screenshot-bookings.png)

## 🚀 Features

- **Bus Route Search**: Search buses by source, destination, and date with support for intermediate stops
- **Route Management**: View all routes with filtering and pagination
- **Seat Booking**: Two-step booking process (allocate → confirm) with 2-minute timeout
- **Booking Management**: View all bookings with detailed information
- **Real-time Availability**: Automatic cleanup of expired bookings
- **Responsive UI**: Clean, modern interface with smooth interactions

## 🏗️ Architecture Overview

The application follows a layered architecture:

- **Handlers**: HTTP request handlers that validate inputs and orchestrate business logic
- **Services**: Business logic layer handling route search, booking allocation, and seat management
- **Models**: Data structures for entities (Route, Bus, Booking, Stop, Availability)
- **Database**: SQLite database with proper schema and seed data
- **Frontend**: Vanilla JavaScript with modern ES6+ features

### Key Design Decisions

- **Database Transactions**: Used for seat allocation to prevent race conditions
- **Availability Table**: Separate table tracking available and committed seats per route/bus
- **Background Cleanup**: Goroutine periodically cleans expired pending bookings
- **Concurrent Safety**: SQLite transactions with IMMEDIATE locking for seat allocation

## 🛠️ Tech Stack

- **Backend**: Go 1.21, Gorilla Mux, SQLite
- **Frontend**: Vanilla JavaScript, HTML5, CSS3
- **Containerization**: Docker, Docker Compose

## 📋 API Endpoints

### 1. Get Routes
**GET** `/api/routes`

Query parameters:
- `source` (optional): Filter by source city
- `destination` (optional): Filter by destination city
- `date` (optional): Filter by departure date (DDMMYYYY format)
- `page` (optional): Page number (default: 1)
- `limit` (optional): Results per page (default: 10)

**Response:**
```json
{
  "data": [
    {
      "route_id": 1,
      "bus_id": 2,
      "source_city": "Bangalore",
      "destination_city": "Chennai",
      "departure_date": "2025-11-01",
      "departure_time": "12:00",
      "arrival_date": "2025-11-02",
      "arrival_time": "08:00",
      "bus_name": "Mercedes-Benz Multi-Axle",
      "total_seats": 36,
      "available_seats": 34
    }
  ],
  "page": 1,
  "limit": 10,
  "total": 50,
  "total_pages": 5
}
```

### 2. Search Routes
**GET** `/api/search`

Query parameters (all required):
- `source`: Source city
- `destination`: Destination city
- `date`: Departure date in DDMMYYYY format
- `page` (optional): Page number (default: 1)
- `limit` (optional): Results per page (default: 10)

**Response:** Same as Get Routes endpoint

### 3. Get Stops
**GET** `/api/stops?route_id={route_id}`

**Response:**
```json
{
  "stops": [
    {
      "stop_id": 1,
      "route_id": 1,
      "city_name": "Vellore",
      "stop_order": 1,
      "arrival_time": "15:00",
      "distance_from_source": 25.5
    }
  ]
}
```

### 4. Book Seat
**POST** `/api/book`

**Request Body:**
```json
{
  "route_id": 1,
  "passenger_name": "John Doe"
}
```

**Response:**
```json
{
  "booking_id": 1,
  "route_id": 1,
  "bus_id": 2,
  "seat_number": 5,
  "passenger_name": "John Doe",
  "booking_status": "pending",
  "created_at": "2025-11-01T10:00:00Z",
  "expires_at": "2025-11-01T10:02:00Z"
}
```

**Note:** Booking expires after 2 minutes if not confirmed.

### 5. Confirm Booking
**POST** `/api/book/confirm`

**Request Body:**
```json
{
  "booking_id": 1
}
```

**Response:**
```json
{
  "booking_id": 1,
  "route_id": 1,
  "bus_id": 2,
  "seat_number": 5,
  "passenger_name": "John Doe",
  "booking_status": "confirmed",
  "created_at": "2025-11-01T10:00:00Z",
  "confirmed_at": "2025-11-01T10:01:00Z"
}
```

### 6. Get Bookings
**GET** `/api/bookings`

Query parameters:
- `page` (optional): Page number (default: 1)
- `limit` (optional): Results per page (default: 10)

**Response:**
```json
{
  "data": [
    {
      "booking_id": 1,
      "route_id": 1,
      "bus_id": 2,
      "seat_number": 5,
      "passenger_name": "John Doe",
      "booking_status": "confirmed",
      "created_at": "2025-11-01T10:00:00Z",
      "confirmed_at": "2025-11-01T10:01:00Z",
      "source_city": "Bangalore",
      "destination_city": "Chennai",
      "departure_date": "2025-11-01",
      "departure_time": "12:00",
      "bus_name": "Mercedes-Benz Multi-Axle"
    }
  ],
  "page": 1,
  "limit": 10,
  "total": 5,
  "total_pages": 1
}
```

## 🐳 Running with Docker

```bash
# Build and start the application
docker-compose up --build

# The application will be available at http://localhost:3000
```

### Environment Variables

- `PORT`: Server port (default: 8080, Docker: 3000)
- `DB_PATH`: Database file path (default: redbus.db, Docker: /data/redbus.db)

## 🗄️ Database Schema

### Tables
- **buses**: Bus information (bus_id, bus_name, total_seats)
- **routes**: Route information (route_id, bus_id, source, destination, dates, times)
- **stops**: Intermediate stops for routes (stop_id, route_id, city_name, stop_order, arrival_time, distance)
- **availability**: Seat availability tracking (route_id, bus_id, available, committed)
- **bookings**: Booking records (booking_id, route_id, bus_id, seat_number, passenger_name, status, timestamps)

### Seed Data

The application seeds:
- 22 buses with varying seat capacities (35-50 seats)
- 20 random routes between major Indian cities
- 30 Bangalore-Chennai routes (one for each day in November 2025)
- 5-7 intermediate stops per route

## 📦 Project Structure

```
redbus/
├── main.go                 # Application entry point
├── database/               # Database initialization and migrations
│   ├── db.go              # DB connection and table creation
│   └── seed.go            # Seed data generation
├── handlers/              # HTTP handlers
│   ├── handler.go        # Handler initialization
│   ├── routes.go         # Route listing handler
│   ├── search.go         # Search handler
│   ├── book.go           # Booking handlers
│   ├── bookings.go       # Bookings listing handler
│   └── stops.go          # Stops handler
├── models/                # Data models
│   ├── route.go
│   ├── bus.go
│   ├── booking.go
│   ├── stop.go
│   └── availability.go
├── services/              # Business logic
│   ├── search_service.go # Route search logic
│   ├── booking_service.go # Booking management
│   └── stop_service.go   # Stop retrieval
├── utils/                 # Utility functions
│   ├── pagination.go     # Pagination helpers
│   └── date.go           # Date formatting
├── static/                # Frontend files
│   ├── index.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       └── app.js
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## 🔒 Concurrency & Safety

- **Seat Allocation**: Uses SQLite transactions with IMMEDIATE locking to prevent overbooking
- **Booking Expiry**: Background goroutine runs every 30 seconds to clean expired pending bookings
- **Availability Tracking**: Separate availability table ensures accurate seat count management

## 🧪 Testing Considerations

The codebase is structured to support unit testing:
- Handlers can be tested with mock HTTP requests
- Services can be tested with in-memory databases
- Models are pure data structures ready for serialization tests

## 📝 Notes

- Date format: API uses DDMMYYYY format (e.g., "01112025" for Nov 1, 2025)
- Booking timeout: Pending bookings expire after 2 minutes
- Seat allocation: Only one seat per booking
- Search supports intermediate stops: Can search from/to any city along a route

## 🚦 Getting Started

1. **Clone the repository**
   ```bash
   git clone https://github.com/mehuled/credbus.git
   cd credbus
   ```

2. **Run with Docker**
   ```bash
   docker-compose up --build
   ```

3. **Access the application**
   - Open http://localhost:3000 in your browser
   - The search page will auto-populate with Bangalore → Chennai route

## 📄 License

This project is part of a system design demonstration.

